package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// land_commander_test.go — S82 GAP9, owner answer Q24 (a): a land
// commander whose printed text lets it be your commander is played from the
// command zone as the turn's land play, paying its commander tax.

const landCommanderTestKey = "test-gap9-land-commander"

// withLandCommanderCatalog makes the catalog answer Spec.LandCommander for
// the test key alone, and restores the hook afterwards.
func withLandCommanderCatalog(t *testing.T) {
	t.Helper()
	prev := CatalogLandCommander
	CatalogLandCommander = func(key string) bool { return key == landCommanderTestKey }
	t.Cleanup(func() { CatalogLandCommander = prev })
}

// pushLandCommander puts a legendary land commander in `p`'s command zone.
// `printed` is whether its text lets it be your commander.
func pushLandCommander(p *Player, printed bool) uuid.UUID {
	c := NewCard("Test City", p.ID)
	c.TypeLine = "Legendary Land"
	c.IsCommander = true
	if printed {
		c.OracleID = landCommanderTestKey
	}
	p.Command.PushTop(c)
	return c.InstanceID
}

func landCommanderTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withLandCommanderCatalog(t)
	g := newActiveGameWithSeats(t, 2)
	toMainPhase(t, g)
	return g, g.Seats[0]
}

// returnToCommandZone puts the land back in its owner's command zone, as
// CR 903.9a's choice would after it died, for the next play's tax.
func returnToCommandZone(t *testing.T, g *Game, p *Player, id uuid.UUID) {
	t.Helper()
	c, err := g.Battlefield.Remove(id)
	if err != nil {
		t.Fatalf("the land is not on the battlefield: %v", err)
	}
	c.Tapped = false
	p.Command.PushTop(c)
}

func TestLandCommanderIsPlayedFromTheCommandZoneAsTheLandPlay(t *testing.T) {
	g, me := landCommanderTable(t)
	id := pushLandCommander(me, true)
	if err := g.CastSpell(me.ID, id, CastSpellParams{FromZone: "command", Strict: true}); err != nil {
		t.Fatalf("play from the command zone: %v", err)
	}
	if findBattlefieldCard(g, id) == nil {
		t.Fatal("the land is not on the battlefield")
	}
	if me.Command.Contains(id) {
		t.Error("the land is still in the command zone")
	}
	if got := g.LandsPlayedThisTurnFor(me.ID); got != 1 {
		t.Errorf("lands played %d, want 1 (it is the turn's land play)", got)
	}
	if got := me.CommanderCasts[id]; got != 1 {
		t.Errorf("command zone count %d, want 1", got)
	}
	// It used the land play: a second land from hand is refused.
	other := pushTypedCardToHandWithCost(me, "Plains", "Basic Land — Plains", "")
	if err := g.CastSpell(me.ID, other, CastSpellParams{}); !errors.Is(err, ErrLandDropUnavailable) {
		t.Errorf("a second land this turn: %v, want ErrLandDropUnavailable", err)
	}
}

func TestLandCommanderPaysCommanderTaxForEachEarlierPlay(t *testing.T) {
	g, me := landCommanderTable(t)
	id := pushLandCommander(me, true)
	if err := g.CastSpell(me.ID, id, CastSpellParams{FromZone: "command", Strict: true}); err != nil {
		t.Fatalf("first play: %v", err)
	}
	returnToCommandZone(t, g, me, id)
	g.GrantAdditionalLandPlayForEffect(me.ID, 1)

	// {2} owed, one Plains: refused, and nothing moves or counts.
	lands := assistLands(g, me, "Plains", 1)
	if err := g.CastSpell(me.ID, id, CastSpellParams{FromZone: "command", Strict: true, AutoTap: true}); err == nil {
		t.Fatal("the second play was made with {1} for a {2} tax")
	}
	if !me.Command.Contains(id) || me.CommanderCasts[id] != 1 || assistTapped(g, lands) != 0 {
		t.Fatalf("a refused play changed the table: in command %v, count %d, tapped %d",
			me.Command.Contains(id), me.CommanderCasts[id], assistTapped(g, lands))
	}
	if got := g.LandsPlayedThisTurnFor(me.ID); got != 1 {
		t.Errorf("lands played %d after the refusal, want 1", got)
	}

	// With a second Plains the tax is paid by tapping both.
	lands = append(lands, assistLands(g, me, "Plains", 1)...)
	if err := g.CastSpell(me.ID, id, CastSpellParams{FromZone: "command", Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("second play with {2}: %v", err)
	}
	if findBattlefieldCard(g, id) == nil {
		t.Fatal("the land is not on the battlefield after paying the tax")
	}
	if got := assistTapped(g, lands); got != 2 {
		t.Errorf("%d Plains tapped for the tax, want 2", got)
	}
	if got := me.CommanderCasts[id]; got != 2 {
		t.Errorf("command zone count %d, want 2", got)
	}
	// The third play owes {4}.
	returnToCommandZone(t, g, me, id)
	var tax int
	g.WithWriteLock(func() { tax = g.LandCommanderTaxForEffect(me.ID, me.Command.Cards[len(me.Command.Cards)-1]) })
	if tax != 4 {
		t.Errorf("third play's tax %d, want 4", tax)
	}
}

func TestOnlyALandCommanderIsPlayedFromTheCommandZone(t *testing.T) {
	g, me := landCommanderTable(t)
	// A legendary land commander whose text says nothing of the kind.
	id := pushLandCommander(me, false)
	if err := g.CastSpell(me.ID, id, CastSpellParams{FromZone: "command", Strict: true}); !errors.Is(err, ErrCantPlayLand) {
		t.Fatalf("an unprinted land commander: %v, want ErrCantPlayLand", err)
	}
	if !me.Command.Contains(id) || g.LandsPlayedThisTurnFor(me.ID) != 0 {
		t.Error("a refused play moved the land or spent the land play")
	}
	// A card that is not a commander, even with the clause, is not one.
	c := NewCard("Test City Copy", me.ID)
	c.TypeLine = "Legendary Land"
	c.OracleID = landCommanderTestKey
	me.Command.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, CastSpellParams{FromZone: "command", Strict: true}); !errors.Is(err, ErrCantPlayLand) {
		t.Errorf("a land in the command zone that is no commander: %v, want ErrCantPlayLand", err)
	}
}

func TestLandCommanderPlayKeepsTheLandPlayRules(t *testing.T) {
	g, me := landCommanderTable(t)
	id := pushLandCommander(me, true)
	// The land play is spent: refused before any tax is paid or counted.
	land := pushTypedCardToHandWithCost(me, "Plains", "Basic Land — Plains", "")
	if err := g.CastSpell(me.ID, land, CastSpellParams{}); err != nil {
		t.Fatalf("the turn's land from hand: %v", err)
	}
	if err := g.CastSpell(me.ID, id, CastSpellParams{FromZone: "command", Strict: true}); !errors.Is(err, ErrLandDropUnavailable) {
		t.Errorf("with the land play spent: %v, want ErrLandDropUnavailable", err)
	}
	if !me.Command.Contains(id) || me.CommanderCasts[id] != 0 {
		t.Error("a refused play moved the land or counted toward the tax")
	}
}

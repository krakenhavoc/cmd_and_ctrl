package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const frontierExplorerOracle = "2224de7b-6717-41fc-b360-00af879075a1"

// frontierExplorerReady seats Frontier Explorer, ready, with {3} to pay.
func frontierExplorerReady(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	effectstest.ToMain(t, g)
	id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Frontier Explorer", TypeLine: "Creature — Cat Scout",
		OracleID: frontierExplorerOracle, Power: 2, Toughness: 1, Owner: me.ID, Controller: me.ID,
	})
	return id
}

func activateFrontierExplorer(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) error {
	t.Helper()
	return g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true})
}

// With a sideboard: nothing is played from it before the ability; after
// it, one basic Plains (not an Island, not a nonbasic Plains) is played as
// the land drop, and only one.
func TestFrontierExplorerPlaysOneBasicPlainsFromTheSideboard(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2,
		effectstest.OutsideCard("Plains", "Basic Land — Plains"),
		effectstest.OutsideCard("Snow-Covered Plains", "Basic Snow Land — Plains"),
		effectstest.OutsideCard("Island", "Basic Land — Island"),
		effectstest.OutsideCard("Scrubland", "Land — Plains Swamp"))
	me := g.Seats[0]
	explorer := frontierExplorerReady(t, g, me)
	plains := effectstest.SideCardID(me, "Plains")
	if err := effectstest.CastFromOutside(g, me, plains, true); err == nil {
		t.Fatal("a Plains was played from outside the game before the ability")
	}
	// {3} and {T}: unpaid it is refused.
	if err := activateFrontierExplorer(t, g, me, explorer); err == nil {
		t.Fatal("the ability was activated without its {3}")
	}
	effectstest.FundOutside(me, 3)
	if err := activateFrontierExplorer(t, g, me, explorer); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if card, ok := effectstest.BattlefieldCard(g, explorer); !ok || !card.Tapped {
		t.Error("Frontier Explorer is not tapped")
	}
	effectstest.PassPriorityAroundTable(t, g)

	for _, name := range []string{"Island", "Scrubland"} {
		if err := effectstest.CastFromOutside(g, me, effectstest.SideCardID(me, name), true); err == nil {
			t.Errorf("%s was played: only a basic Plains card may be", name)
		}
	}
	var left int
	g.WithWriteLock(func() { left = g.LandDropsRemainingLocked(me.ID) })
	if err := effectstest.CastFromOutside(g, me, effectstest.SideCardID(me, "Snow-Covered Plains"), true); err != nil {
		t.Fatalf("play a basic Plains: %v", err)
	}
	var after int
	g.WithWriteLock(func() { after = g.LandDropsRemainingLocked(me.ID) })
	if after != left-1 {
		t.Errorf("land drops %d, want %d: the Plains is the land drop", after, left-1)
	}
	// One card: a second land drop does not reopen it.
	g.WithWriteLock(func() { me.LandDropsPerTurn++ })
	if err := effectstest.CastFromOutside(g, me, plains, true); err == nil {
		t.Error("a second Plains was played: the ability allows one")
	}
}

// The right lasts until end of turn.
func TestFrontierExplorerRightEndsWithTheTurn(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2, effectstest.OutsideCard("Plains", "Basic Land — Plains"))
	me := g.Seats[0]
	explorer := frontierExplorerReady(t, g, me)
	effectstest.FundOutside(me, 3)
	if err := activateFrontierExplorer(t, g, me, explorer); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var live bool
	g.WithWriteLock(func() { live = g.OutsidePlayRightLocked(me.ID) != nil })
	if !live {
		t.Fatal("no right after the ability resolved")
	}
	effectstest.AdvanceOneTurnForTest(t, g)
	g.WithWriteLock(func() { live = g.OutsidePlayRightLocked(me.ID) != nil })
	if live {
		t.Error("the right outlived the turn")
	}
}

// With the card database as the pool, the naming pick offers only basic
// Plains, and the named Plains is played as the land drop.
func TestFrontierExplorerNamesOnlyABasicPlainsFromTheDatabase(t *testing.T) {
	prev := game.OutsideCollection
	game.OutsideCollection = effectstest.TestCollection{Cards: []game.Card{
		effectstest.DbCard("Plains", "Basic Land — Plains", ""),
		effectstest.DbCard("Island", "Basic Land — Island", ""),
		effectstest.DbCard("Scrubland", "Land — Plains Swamp", ""),
		effectstest.DbCard("Savannah Lions", "Creature — Cat", "", "W"),
	}}
	t.Cleanup(func() { game.OutsideCollection = prev })
	g := effectstest.NewSideboardCatalogGame(t, 2)
	me := g.Seats[0]
	explorer := frontierExplorerReady(t, g, me)
	effectstest.FundOutside(me, 3)
	if err := activateFrontierExplorer(t, g, me, explorer); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.NameOutsideCardToPlay(me.ID); err != nil {
		t.Fatalf("outside_play: %v", err)
	}
	c := effectstest.LatestCollectionPickFor(g, me.ID)
	if c == nil {
		t.Fatal("no naming pick")
	}
	for _, name := range []string{"Island", "Scrubland", "Savannah Lions"} {
		if err := g.ResolveOutsideCollection(c.ID, me.ID, []string{name}); err == nil {
			t.Errorf("%s was accepted as a basic Plains card", name)
		}
	}
	if err := g.ResolveOutsideCollection(c.ID, me.ID, []string{"Plains"}); err != nil {
		t.Fatalf("name Plains: %v", err)
	}
	plains := effectstest.SideCardID(me, "Plains")
	if err := effectstest.CastFromOutside(g, me, plains, true); err != nil {
		t.Fatalf("play the named Plains: %v", err)
	}
	if card, ok := effectstest.BattlefieldCard(g, plains); !ok || card.Controller != me.ID {
		t.Error("the Plains is not on the battlefield")
	}
}

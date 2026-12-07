package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	g4Assemble = "13c97cb2-fc77-4d4b-8cfb-747f4d448151"
	g4Antique  = "f002dd34-a58d-4bd2-a914-39042f7f264a"
)

func g4SeatIndex(g *game.Game, id uuid.UUID) int {
	for i, s := range g.Seats {
		if s.ID == id {
			return i
		}
	}
	return 0
}

func g4Find(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func TestG004CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		g4Assemble: "Assemble from Parts",
		g4Antique:  "Antique Collector",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestG004AssembleFromPartsGrantsAGraveyardZombieCopy(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushGraveyardCardForTest(me, "Grizzly")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == bear {
				me.Graveyard.Cards[i].TypeLine = "Creature — Bear"
				me.Graveyard.Cards[i].Power, me.Graveyard.Cards[i].Toughness = 2, 2
				me.Graveyard.Cards[i].Colors = []string{"G"}
			}
		}
	})
	effectstest.AdvanceToMainOf(t, g, g4SeatIndex(g, me.ID))
	effectstest.CastCatalogSpell(t, g, "Assemble from Parts", "Instant", g4Assemble, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(g4Find(g, bear).Perpetual); n != 1 {
		t.Fatalf("the card has %d perpetual changes, want 1", n)
	}
	effectstest.B06AddMana(me, "C", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("the granted ability: %v", err)
	}
	if !g.Exile.Contains(bear) {
		t.Error("the cost did not exile the card")
	}
	effectstest.PassPriorityAroundTable(t, g)
	var token game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Grizzly" {
			token = c
		}
	}
	if token.InstanceID == uuid.Nil || !token.IsToken() {
		t.Fatalf("no Grizzly token on the battlefield")
	}
	eff := g4Find(g, token.InstanceID).Effective()
	if eff.Power != 4 || eff.Toughness != 4 {
		t.Errorf("token is %d/%d, want 4/4", eff.Power, eff.Toughness)
	}
	if len(eff.Colors) != 1 || eff.Colors[0] != "B" {
		t.Errorf("token colors %v, want black", eff.Colors)
	}
	hasSub := func(want string) bool {
		for _, s := range eff.Subtypes {
			if s == want {
				return true
			}
		}
		return false
	}
	if !hasSub("Zombie") || !hasSub("Bear") {
		t.Errorf("token subtypes %v, want Zombie in addition to Bear", eff.Subtypes)
	}
	if g.Exile.Contains(bear) {
		t.Error("the exiled card was not shuffled into its owner's library")
	}
	inLibrary := false
	for _, c := range me.Library.Cards {
		if c.InstanceID == bear {
			inLibrary = true
		}
	}
	if !inLibrary {
		t.Error("the card is not in its owner's library")
	}
}

func TestG004AssembleFromPartsRefusesACardInAnotherGraveyard(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	_ = me
	theirs := effectstest.PushGraveyardCardForTest(opp, "Theirs")
	effectstest.AdvanceToMainOf(t, g, g4SeatIndex(g, me.ID))
	if err := effectstest.CastCatalogSpellErr(t, g, "Assemble from Parts", "Instant", g4Assemble, []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}); err == nil {
		t.Error("a card in an opponent's graveyard was a legal target")
	}
}

// g4Enter puts a catalog card into a player's hand and onto the battlefield
// through the real entry.
func g4Enter(t *testing.T, g *game.Game, p *game.Player, c game.Card) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	p.Hand.PushTop(c)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, c.InstanceID); err != nil {
		t.Fatalf("enter %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func TestG004AntiqueCollectorGivesEveryCreatureAShuffleAndInvestigateGrant(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	collector := g4Enter(t, g, me, game.Card{Name: "Antique Collector", TypeLine: "Creature — Human Rogue", OracleID: g4Antique,
		ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	effectstest.PassPriorityAroundTable(t, g)
	late := effectstest.PushVanillaCreature(g, me.ID, "Late Bear", 2, 2)
	for id, want := range map[uuid.UUID]int{bear: 1, collector: 1, late: 0} {
		if n := len(g4Find(g, id).Perpetual); n != want {
			t.Errorf("%s has %d perpetual changes, want %d", g4Find(g, id).Name, n, want)
		}
	}
	library := len(me.Library.Cards)
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(bear); err != nil {
			t.Errorf("sacrifice: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Graveyard.Contains(bear) {
		t.Error("the Bear is still in the graveyard")
	}
	inLibrary := false
	for _, c := range me.Library.Cards {
		inLibrary = inLibrary || c.InstanceID == bear
	}
	if !inLibrary || len(me.Library.Cards) != library+1 {
		t.Errorf("the Bear is not shuffled into the library (%d cards, was %d)", len(me.Library.Cards), library)
	}
	clues := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Clue" {
			clues++
		}
	}
	if clues != 1 {
		t.Errorf("%d Clues, want 1", clues)
	}
}

func TestG004AntiqueCollectorDecliningLeavesTheCreatureInTheGraveyard(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g4Enter(t, g, me, game.Card{Name: "Antique Collector", TypeLine: "Creature — Human Rogue", OracleID: g4Antique,
		ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(bear) })
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(bear) {
		t.Error("the Bear left the graveyard after declining")
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Clue" {
			t.Error("a Clue was made after declining")
		}
	}
}

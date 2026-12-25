package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_mill_each_opponent_8159_test.go — #8159: Ruin
// Crab's "each opponent mills three cards" was a closure with no
// footprint, so every landfall batch it was in asked (53 prompts in the
// trig52 audit, seed 5202000: beside Lotus Cobra; seed 5200003: beside
// Tatyova and Aesi).

const (
	ruinCrabOracle8159 = "8afc00d4-a1c6-4329-af2c-a7f58a0c33e7"
	aesiOracle8159     = "6511f317-bd38-46d0-b800-7125a3f420da"
)

func TestRuinCrabDeclaresAMillEachOpponentFootprint(t *testing.T) {
	rows := game.CatalogTriggers(ruinCrabOracle8159)
	if len(rows) != 1 {
		t.Fatalf("%d rows, want 1", len(rows))
	}
	fp := rows[0].Footprint
	if len(fp) != 1 || fp[0].Kind != game.FootprintMillEachOpponent || fp[0].N != 3 {
		t.Fatalf("footprint %+v, want one mill-each-opponent step of 3", fp)
	}
}

func graveyardSizes(g *game.Game, except uuid.UUID) map[uuid.UUID]int {
	out := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		if p.ID != except {
			out[p.ID] = p.Graveyard.Size()
		}
	}
	return out
}

// Ruin Crab, Tatyova and Tireless Provisioner on one land: each opponent's
// mill, the controller's gain and draw, and a Treasure touch different
// players' cards, and nothing at the table watches a mill. No prompt.
func TestRuinCrabBesideTatyovaAndProvisionerDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	landfallBoard(t, g, me)
	effectstest.PushCatalogPermanent(g, me.ID, "Ruin Crab", "Creature — Crab", ruinCrabOracle8159, false)
	effectstest.ToMain(t, g)
	hand, yards := me.Hand.Size(), graveyardSizes(g, me.ID)

	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if before, _ := settleLandfall(t, g, me, uuid.Nil); before != 0 {
		t.Fatalf("%d order prompts, want none", before)
	}
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d, want 1", got)
	}
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		if got := p.Graveyard.Size() - yards[p.ID]; got != 3 {
			t.Errorf("an opponent milled %d, want 3", got)
		}
	}
}

// Aesi's "you may draw a card" is a choice made after the milled cards
// are seen: the mill reveals cards, so the prompt stays.
func TestRuinCrabBesideAnOptionalDrawStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Ruin Crab", "Creature — Crab", ruinCrabOracle8159, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Aesi, Tyrant of Gyre Strait", "Legendary Creature — Serpent", aesiOracle8159, false)
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt, want one")
	}
}

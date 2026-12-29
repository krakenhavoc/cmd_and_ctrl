package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_sacrifice_filter_9896_test.go — #9896's Bloodroot
// Apothecary row (seed 13504 t6): two Echoing Assault "sacrifice the token"
// items, each for its own creature token, asked for an order because the
// Apothecary watches sacrifices. It sees only a noncreature token being
// sacrificed (Purpose.SacrificedNoncreatureToken), and a creature token is
// sacrificed whatever the order.

const bloodrootApothecary9896Oracle = "09ecb8df-2a17-4e5a-814c-474bce54794d"

// apothecaryBoard is the opponent's Apothecary beside two delayed
// sacrifices from one source, one per permanent `make` gives the active
// player.
func apothecaryBoard(t *testing.T, make func(g *game.Game, me *game.Player) uuid.UUID) (g *game.Game, me *game.Player, sacrificed []uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, opp.ID, "Bloodroot Apothecary", "Creature — Squirrel Druid", bloodrootApothecary9896Oracle, false)
	kiki := effectstest.PushCatalogPermanent(g, me.ID, "Kiki-Jiki, Mirror Breaker", "Legendary Creature — Goblin Shaman", kikiJiki8215Oracle, false)
	sacrificed = []uuid.UUID{make(g, me), make(g, me)}
	sameSourceSacrifices(g, me.ID, kiki, false, sacrificed...)
	return g, me, sacrificed
}

func TestApothecaryBesideTwoCreatureTokenSacrificesDoesNotAsk(t *testing.T) {
	g, me, tokens := apothecaryBoard(t, func(g *game.Game, me *game.Player) uuid.UUID { return vanillaToken(g, me.ID) })
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, id := range tokens {
		if g.Battlefield.Contains(id) {
			t.Errorf("token %s was not sacrificed", id)
		}
	}
	if me.Poison != 0 {
		t.Errorf("%d poison counters for creature tokens, want 0", me.Poison)
	}
}

// Two Treasures are noncreature tokens the Apothecary sees: the check
// can't set it aside, and the batch still asks.
func TestApothecaryBesideTwoTreasureSacrificesStillAsks(t *testing.T) {
	g, _, _ := apothecaryBoard(t, effectstest.PushTreasure)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt beside two Treasure sacrifices, want one")
	}
}

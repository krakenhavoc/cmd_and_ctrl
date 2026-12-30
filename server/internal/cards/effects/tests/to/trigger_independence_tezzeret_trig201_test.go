package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_tezzeret_trig201_test.go — trig201's audit (seed
// 201407 T13): Tezzeret, Cruel Captain's "Whenever an artifact you control
// enters, put a loyalty counter on Tezzeret" was a closure, so beside
// Solemn Simulacrum's land search it asked "The game can't yet compare
// Tezzeret's trigger with the others". It is now a declared counter on
// Tezzeret (CounterOnThis), as Nissa of Shadowed Boughs' is. The batch
// still asks, for Solemn's search, which declares no footprint (trig201's
// issue lists it).

func TestTezzeretsLoyaltyBesideSolemnsSearchIsDescribed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.ToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Tezzeret, Cruel Captain", "Legendary Planeswalker — Tezzeret", effectstest.OracleByName("Tezzeret, Cruel Captain"), false)
	effectstest.EnterFromHand(t, g, me.ID, "Solemn Simulacrum", "Artifact Creature — Golem", effectstest.OracleByName("Solemn Simulacrum"))
	if c := effectstest.SettleUntilOrderPrompt(t, g); c != nil && strings.Contains(c.TriggerOrderWhy, "Tezzeret") {
		t.Fatalf("asked for Tezzeret: %q", c.TriggerOrderWhy)
	}
}

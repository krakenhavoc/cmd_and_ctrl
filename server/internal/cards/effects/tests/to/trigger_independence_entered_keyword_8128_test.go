package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_entered_keyword_8128_test.go — #8128: Rapid
// Augmenter's "whenever another creature you control with base power 1
// enters, it gains haste until end of turn" was a closure with no
// footprint, so an entry batch spread across it and another permanent's
// trigger always asked (seed 4949106: beside Nesting Dovehawk's counter).

const rapidAugmenterOracle8128 = "098a43e3-341d-4b27-8c17-ef5990e21b0a"

func augmenterAndMarwyn(g *game.Game, me *game.Player) {
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Rapid Augmenter", "Creature — Otter Artificer", rapidAugmenterOracle8128, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Marwyn, the Nurturer", "Legendary Creature — Elf Druid", effectstest.B10MarwynOracle, false)
}

// A cast 1/1 Elf: Rapid Augmenter's haste on the Elf and Marwyn's counter
// on herself touch two different objects.
func TestRapidAugmenterBesideMarwynDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	augmenterAndMarwyn(g, me)
	elf := effectstest.B20CastCreature(t, g, me, "Llanowar Elves", "Creature — Elf Druid", "", 1, 1)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOf(g, elf, "haste") {
		t.Error("the Elf did not gain haste")
	}
}

// Trostani's gain reads the same Elf's toughness, which the haste record
// writes: the two touch one object, so the prompt stays.
func TestRapidAugmenterStillAsksBesideAReadOfTheSameCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	augmenterAndMarwyn(g, me)
	effectstest.B12Push(g, me.ID, "Trostani, Selesnya's Voice", "Legendary Creature — Dryad", effectstest.TrostaniOracle, 2, 5)
	before := promptsByReason(t, game.TriggerOrderReasonObjectTie)
	effectstest.B20CastCreature(t, g, me, "Llanowar Elves", "Creature — Elf Druid", "", 1, 1)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("no prompt, want one")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonObjectTie) - before; got != 1 {
		t.Errorf("counted %v under object_tie, want 1 (%q)", got, ch.TriggerOrderWhy)
	}
}

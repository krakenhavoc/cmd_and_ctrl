package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_draw_statics_8127_test.go — #8127: a creature
// token entering under Trostani and Caretaker's Talent puts Trostani's
// "gain life equal to its toughness" beside the Talent's "draw a card".
// The check read the draw as something the Talent's own "creature tokens
// you control get +2/+2" could see, and asked every time (seed 4949106,
// T8–T16), though a draw moves a card between two hidden zones, which a
// static reads only when it declares a hand or a library.

const (
	caretakersTalentOracle8127 = "c97957a2-8310-4cff-8aad-871b7901d124"
	kagemaroOracle8127         = "da3e399f-6801-4e4d-9b1d-ba15fcfb7ee4"
)

// trostaniAndTalent seats Trostani and Caretaker's Talent for me and
// returns a 1/1 creature token that has just been put onto the
// battlefield, not yet announced.
func trostaniAndTalent(t *testing.T, g *game.Game, me uuid.UUID) uuid.UUID {
	t.Helper()
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.B12Push(g, me, "Trostani, Selesnya's Voice", "Legendary Creature — Dryad", effectstest.TrostaniOracle, 2, 5)
	effectstest.PushCatalogPermanent(g, me, "Caretaker's Talent", "Enchantment — Class", caretakersTalentOracle8127, false)
	effectstest.ToMain(t, g)
	return effectstest.B32Token(g, me, "Soldier", 1, 1)
}

func TestTrostaniBesideCaretakersTalentsDrawDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	token := trostaniAndTalent(t, g, me.ID)
	life, hand := me.Life, len(me.Hand.Cards)
	before := promptsByReason(t, game.TriggerOrderReasonCharacteristic)
	enterTogether(g, me.ID, token)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if got := promptsByReason(t, game.TriggerOrderReasonCharacteristic) - before; got != 0 {
		t.Errorf("counted %v under characteristic, want 0", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - hand; got != 1 {
		t.Errorf("drew %d, want 1", got)
	}
	// The Talent's anthem only applies at level 3, so the token is 1/1.
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want +1 (the token's toughness)", life, me.Life)
	}
}

// A P/T static that reads a hand keeps the prompt, and so does a token
// made beside Trostani's gain: the anthem reads the battlefield.
func TestTrostaniBesideADrawStillAsksWhereAStaticCanSeeIt(t *testing.T) {
	t.Run("Kagemaro's toughness is the cards in its controller's hand", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Kagemaro, First to Suffer", "Legendary Creature — Demon Spirit", kagemaroOracle8127, 0, 0)
		token := trostaniAndTalent(t, g, me.ID)
		before := promptsByReason(t, game.TriggerOrderReasonCharacteristic)
		enterTogether(g, me.ID, token)
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if ch == nil {
			t.Fatal("a hand-reading P/T static must keep the prompt")
		}
		if got := promptsByReason(t, game.TriggerOrderReasonCharacteristic) - before; got != 1 {
			t.Errorf("counted %v under characteristic, want 1 (%q)", got, ch.TriggerOrderWhy)
		}
	})
}

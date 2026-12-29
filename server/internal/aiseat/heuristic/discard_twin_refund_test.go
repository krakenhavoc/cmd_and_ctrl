package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counterCard is a hard counter ("counter target spell") at cost, with
// refund set the way Mana Drain declares it (Purpose.CounterRefundsMana).
func counterCard(id, name, cost string, refund bool) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TargetMode = "stack_spell"
	c.Purpose = &protocol.PurposeView{
		TargetsSpell:       true,
		CounterRefundsMana: refund,
		Answers:            &[]string{"remove"},
	}
	return c
}

func refundOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.DiscardTwinCountsRefund = false
	return heuristic.NewWithConfig(cfg)
}

// Config.DiscardTwinCountsRefund (discard_twin.go, #9983): at the same
// cost, Mana Drain does what Counterspell does and refunds the mana, so
// Counterspell is the discard. Off, the refund makes them no twins, the
// two keep the same price and the first card in hand goes.
func TestDiscardKeepsTheCounterThatRefunds(t *testing.T) {
	drain := counterCard(cardID(1), "Mana Drain", "{U}{U}", true)
	spell := counterCard(cardID(2), "Counterspell", "{U}{U}", false)
	in := ownDiscard(t, 30, 6, drain, spell)
	wantDiscard(t, in, refundOff(), "Mana Drain")
	wantDiscard(t, in, heuristic.New(), "Counterspell")
}

// From judged129 (seed 12910305, round 8 cleanup): Counterspell is the
// cheaper twin of Force of Negation and keeps above it, and Mana Drain
// keeps above both. Off, Mana Drain kept its mana value and went first.
func TestDiscardRefundTwinKeepsTheChainOrder(t *testing.T) {
	drain := counterCard(cardID(1), "Mana Drain", "{U}{U}", true)
	spell := counterCard(cardID(2), "Counterspell", "{U}{U}", false)
	force := counterCard(cardID(3), "Force of Negation", "{1}{U}{U}", false)
	in := ownDiscard(t, 30, 6, drain, spell, force)
	wantDiscard(t, in, refundOff(), "Mana Drain")
	wantDiscard(t, in, heuristic.New(), "Force of Negation")

	// Without Force of Negation in hand, Counterspell still goes first.
	wantDiscard(t, ownDiscard(t, 30, 6, spell, drain), heuristic.New(), "Counterspell")
}

// A counter without the refund is never the twin of one with it, however
// cheap: a one-mana plain counter keeps its mana value against Mana Drain.
func TestDiscardPlainCounterIsNoTwinOfARefund(t *testing.T) {
	pierce := counterCard(cardID(1), "Cheap Counter", "{U}", false)
	drain := counterCard(cardID(2), "Mana Drain", "{U}{U}", true)
	in := ownDiscard(t, 30, 6, drain, pierce)
	for _, p := range []*heuristic.Policy{heuristic.New(), refundOff()} {
		wantDiscard(t, in, p, "Cheap Counter")
	}
}

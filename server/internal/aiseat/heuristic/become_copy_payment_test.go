package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// become_copy_payment_test.go is #7532's Config.CopyPaymentReadsTargets
// (become_copy_payment.go), from #3615 judged48.

const shifterPay = "Aurora Shifter — pay {E}{E} to copy another creature you control?: "

// TestAuroraShifterDeclinesToCopyItsLegendaryCommander pins
// judged-0b55282f-503-s0 (seed 7585104) and judged-3f2b2dea-1025-s1 (seed
// 7585105): Satya, Aetherflux Genius is the only other creature, so the
// copy is a second Satya and the legend rule takes one. With the switch
// the bot declines; without it, it pays as it did in the games.
func TestAuroraShifterDeclinesToCopyItsLegendaryCommander(t *testing.T) {
	for _, id := range []string{"judged-0b55282f-503-s0", "judged-3f2b2dea-1025-s1"} {
		if got := pickedLabel(t, DefaultConfig(), id); got != shifterPay+"decline" {
			t.Errorf("%s: with CopyPaymentReadsTargets the bot chose %q, want decline", id, got)
		}
		off := DefaultConfig()
		off.CopyPaymentReadsTargets = false
		if got := pickedLabel(t, off, id); got != shifterPay+"pay {E}{E}" {
			t.Errorf("%s: without CopyPaymentReadsTargets the bot chose %q, want the payment it made", id, got)
		}
	}
}

// TestAuroraShifterStillPaysForABetterCopy: judged39's
// judged-0dce49f8-1253-s3 has Eldrazi Displacer and Overclocked
// Electromancer beside Satya, so a copy is worth paying for. The frozen
// window is the pick after the payment; its board is the payment's, so the
// payment is asked of it with the question the card asks.
func TestAuroraShifterStillPaysForABetterCopy(t *testing.T) {
	in := loadStrengthPosition(t, "judged-0dce49f8-1253-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	src := in.Moves[0].Source.String()
	two := 2
	pc := &protocol.PendingChoiceView{Kind: choicePayUnless, Chooser: st.me, Source: src,
		Reason: "Aurora Shifter — pay {E}{E} to copy another creature you control?", PayEnergy: &two}
	if p.idleBecomeCopyPayment(st, pc) {
		t.Fatal("the payment was declined with Displacer and Electromancer to copy")
	}
}

// TestBecomeCopyPaymentWording: only a payment that buys a copy of
// another creature is read.
func TestBecomeCopyPaymentWording(t *testing.T) {
	for text, want := range map[string]bool{
		"Aurora Shifter — pay {E}{E} to copy another creature you control?":                           true,
		"Saheeli, Radiant Creator — pay {E}{E}{E} to create a token copy of a permanent you control?": false,
		"Mana Vault — pay {4} to untap it?":                                                           false,
	} {
		if got := becomeCopyPaymentText(text); got != want {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}

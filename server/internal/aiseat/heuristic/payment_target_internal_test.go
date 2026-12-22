package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestAPaymentDoesNotSacrificeItsTarget pins #3615 judged26's
// judged-b1a7f030-1590-s2 (#7264): every land tapped, the only mana a
// summoning-sick Eldrazi Spawn, and Skullclamp's Equip {1} offered onto
// the Spawn and three other creatures. Paying sacrifices the Spawn, so
// the equip onto it would be countered and an equip elsewhere spends
// the creature the clamp draws two from next turn: the bot passes. With
// the switch off it equips the Spawn. With a land untapped the Spawn
// survives the payment, and the clamp goes onto it for the draws.
func TestAPaymentDoesNotSacrificeItsTarget(t *testing.T) {
	in := loadStrengthPosition(t, "judged-b1a7f030-1590-s2")
	chose := func(cfg Config) string {
		t.Helper()
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := chose(DefaultConfig()); got != "Pass priority" {
		t.Errorf("chose %q, want Pass priority: the {1} can only be paid by sacrificing the Spawn", got)
	}
	off := DefaultConfig()
	off.PaymentKeepsTarget = false
	if got := chose(off); got != "Skullclamp: Equip {1} targeting Eldrazi Spawn" {
		t.Errorf("switch off: chose %q, want the old equip onto the Spawn", got)
	}
	// The guard: a land pays, so the Spawn is the clamp's host again.
	cards := in.View.Battlefield.Cards
	for i := range cards {
		if cards[i].Controller == in.Seat.String() && isLand(&cards[i]) {
			cards[i].Tapped = false
			break
		}
	}
	if got := chose(DefaultConfig()); !strings.HasSuffix(got, "targeting Eldrazi Spawn") {
		t.Errorf("a land untapped: chose %q, want Skullclamp onto the Spawn for the draws", got)
	}
}

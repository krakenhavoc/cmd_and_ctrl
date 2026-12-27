package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// umbra_armor_test.go is #9010's Config.ShieldsSeeUmbraArmor: an Aura
// with umbra armor (CR 702.89a) keeps the creature it enchants through a
// destruction, so combat reads it as shielded.

func TestIssue9010Switch(t *testing.T) {
	if !heuristic.DefaultConfig().ShieldsSeeUmbraArmor {
		t.Error("want ShieldsSeeUmbraArmor on in DefaultConfig")
	}
	if heuristic.BaselineConfig().ShieldsSeeUmbraArmor {
		t.Error("want ShieldsSeeUmbraArmor off in BaselineConfig")
	}
}

func umbraArmored(cantRegen bool) cardOpt {
	return func(c *protocol.CardView) {
		c.UmbraArmor = 1
		c.CantBeRegenerated = cantRegen
	}
}

func umbraBlind(c *heuristic.Config) { c.ShieldsSeeUmbraArmor = false }

// The audit's window (seed 2420406, turn 47): a 3/3 blocking a 3/3
// attacker trades, unless an umbra armor Aura takes the attacker's
// destruction. Then the block only loses the 3/3, and at 30 life the bot
// takes the 3. "Can't be regenerated" doesn't stop umbra armor.
func TestBlockDoesNotTradeWithAnUmbraArmoredAttacker(t *testing.T) {
	board := func(tweak func(*heuristic.Config), opts ...cardOpt) string {
		atk := creature(cardID(20), 1, "Ogre", 3, 3, append(opts, attacking(0))...)
		mine := []protocol.CardView{creature(cardID(1), 0, "Bear", 3, 3)}
		in := blockBoard(t, newSeat(0, withLife(30)), mine, []protocol.CardView{atk})
		got, _ := blockedOn(t, in, tweak)
		return got
	}
	if got := board(nil); got == "" {
		t.Fatalf("no umbra: no block, want the trade (the test no longer shows #9010)")
	}
	for _, cant := range []bool{false, true} {
		if got := board(nil, umbraArmored(cant)); got != "" {
			t.Errorf("umbra armor (can't be regenerated %v): blocked %q, want no block", cant, got)
		}
		if got := board(umbraBlind, umbraArmored(cant)); got == "" {
			t.Errorf("umbra armor (can't be regenerated %v), switch off: no block, want the old trade", cant)
		}
	}
}

// A deathtoucher's attack trades up into any blocker, but not into one
// whose umbra armor takes the destruction.
func TestAttackHoldsADeathtoucherAgainstAnUmbraArmoredBlocker(t *testing.T) {
	swing := "Attack Seat1 with " + cardID(10)
	if got := attackInto(t, nil); got != swing {
		t.Fatalf("no umbra: chose %q, want the swing", got)
	}
	if got := attackInto(t, nil, umbraArmored(false)); got == swing {
		t.Errorf("swung the Snake into a 5/5 its umbra armor keeps")
	}
	if got := attackInto(t, umbraBlind, umbraArmored(false)); got != swing {
		t.Errorf("switch off: chose %q, want the old swing", got)
	}
}

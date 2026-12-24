package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestChandrasIgnitionIsPricedAsASweep is #7655's
// judged-207ddd13-1306-s2, frozen before the card declared its sweep: with
// the declaration, the 8/8's damage to each other creature beats unlocking
// a Room, and the 8/8 is the creature that deals it. Without CountSweeps
// the counted sweep finds nothing to kill.
func TestChandrasIgnitionIsPricedAsASweep(t *testing.T) {
	in := loadStrengthInput(t, "judged-207ddd13-1306-s2")
	declared := false
	for i := range in.View.Seats {
		for j := range in.View.Seats[i].Hand.Cards {
			if c := &in.View.Seats[i].Hand.Cards[j]; c.Name == "Chandra's Ignition" {
				c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{
					Matches: "creatures", How: "damage", AmountCounted: "target_power", SparesTarget: true}}
				declared = true
			}
		}
	}
	if !declared {
		t.Fatal("no Chandra's Ignition in hand")
	}
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	const want = "Cast Chandra's Ignition targeting Valgavoth, Harrower of Souls"
	// ForcedDrawKills (#6610) is off here: it finds that Blood Pact and the
	// attack kill heuristic3 under Fate Unraveler, and a kill line goes
	// first. The sweep stamped here leaves out the damage to each opponent,
	// with which the kill search finds the Ignition's own line
	// (suite.TestChandrasIgnitionPosition7655WithTheSweepStamped).
	on := DefaultConfig()
	on.ForcedDrawKills = false
	if got := pick(on); got != want {
		t.Errorf("chose %q, want %q", got, want)
	}
	off := on
	off.CountSweeps = false
	if got := pick(off); got == want {
		t.Error("CountSweeps off still casts the Ignition")
	}
}

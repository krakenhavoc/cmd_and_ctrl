package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestDeepAnalysisGoesBeforeRemovalOnItsWindow pins #6768's
// Config.DiscardSeesCheapFlashback on judged-403ae8ad-1380-s2. The frozen
// view predates flashback_cost and flashback_life, so the position stays a
// known miss; with the fields a live view now carries on Deep Analysis,
// today's heuristic makes the judge's discard, and with the switch off it
// still throws away Rapid Hybridization.
func TestDeepAnalysisGoesBeforeRemovalOnItsWindow(t *testing.T) {
	const id = "judged-403ae8ad-1380-s2"
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = p
		}
	}
	stamped := false
	// The view's seats and hand are copied: the loaded suite is shared.
	seats := append(pos.Input.View.Seats[:0:0], pos.Input.View.Seats...)
	for i := range seats {
		if seats[i].ID != pos.Input.Seat.String() {
			continue
		}
		hand := append(seats[i].Hand.Cards[:0:0], seats[i].Hand.Cards...)
		for j := range hand {
			if hand[j].Name == "Deep Analysis" {
				hand[j].FlashbackCost, hand[j].FlashbackLife = "{1}{U}", 3
				stamped = true
			}
		}
		seats[i].Hand.Cards = hand
	}
	if !stamped {
		t.Fatalf("%s: no Deep Analysis in hand in %s", id, strengthDir)
	}
	pos.Input.View.Seats = seats
	one := []Position{pos}
	if r := Run(context.Background(), one, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s with the live fields: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.DiscardSeesCheapFlashback = false
	if r := Run(context.Background(), one, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("%s agrees with DiscardSeesCheapFlashback off too; the switch is not what fixes it", id)
	}
}

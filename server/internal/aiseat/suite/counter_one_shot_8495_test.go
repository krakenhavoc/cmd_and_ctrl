package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestACounterIsKeptOffAOneShotBauble pins Config.CounterOneShotByEffect
// (counter_one_shot.go, #8495) on wasted-counter-454971ba-739-s1
// (bot177's audit, seed 1770000, turn 5): seat 1 cast a free Fierce
// Guardianship at the leader's Wayfarer's Bauble, whose only row
// sacrifices it for a basic land. Today's heuristic keeps the counter;
// with the switch off it casts it, as it did in the game.
//
// Config.CounterProxyByManaPaid (#8613) keeps it off as well: the free
// Fierce Guardianship loses its {1}{U}{U} proxy beside An Offer You
// Can't Refuse paid for at the same spell. So the off arm turns both
// switches off.
func TestACounterIsKeptOffAOneShotBauble(t *testing.T) {
	const id = "wasted-counter-454971ba-739-s1"
	var pos *Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = &p
			break
		}
	}
	if pos == nil {
		t.Fatalf("no %s in %s", id, strengthDir)
	}
	if r := Run(context.Background(), []Position{*pos}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.CounterOneShotByEffect = false
	off.CounterProxyByManaPaid = false
	if r := Run(context.Background(), []Position{*pos}, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("%s agrees with CounterOneShotByEffect off too; the switch is not what fixes it", r.ID)
	}
}

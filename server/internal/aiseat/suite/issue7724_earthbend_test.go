package suite

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestEarthbentBlockerOnItsWindow pins #7724's Config.BlockEarthbendReturns
// on judged-2b0cd995-1635-s1. The frozen view predates the fields the
// price reads (the earthbend return's `returns`, Bristly Bill's and Druid
// Class's landfall_payoff), so it stays a known miss; with them stamped
// as a live view now carries them, today's heuristic blocks Teysa Karlov
// with the earthbent Smoldering Marsh, and with the switch off it does
// not.
func TestEarthbentBlockerOnItsWindow(t *testing.T) {
	const id = "judged-2b0cd995-1635-s1"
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
	live := stampEarthbend(t, *pos)
	if r := Run(context.Background(), []Position{live}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s with the live fields: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.BlockEarthbendReturns = false
	if r := Run(context.Background(), []Position{live}, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("%s agrees with BlockEarthbendReturns off too; the switch is not what fixes it", r.ID)
	}
}

// stampEarthbend returns pos with the #7724 fields on copies: the
// return's `returns`, and the landfall rows of Bristly Bill and Druid
// Class. The frozen position is left alone.
func stampEarthbend(t *testing.T, pos Position) Position {
	t.Helper()
	view := pos.Input.View
	view.DelayedTriggers = slices.Clone(view.DelayedTriggers)
	stamped := 0
	for i := range view.DelayedTriggers {
		if dt := &view.DelayedTriggers[i]; dt.On != nil && slices.Contains(dt.On, "ltb") && len(dt.Cards) == 1 {
			dt.Returns = protocol.DelayedReturnsTapped
			stamped++
		}
	}
	rows := map[string]protocol.LandfallPayoffView{
		"Bristly Bill, Spine Sower": {TargetCounters: 1},
		"Druid Class":               {LifeGain: 1},
	}
	view.Battlefield.Cards = slices.Clone(view.Battlefield.Cards)
	for i := range view.Battlefield.Cards {
		c := &view.Battlefield.Cards[i]
		pay, ok := rows[c.Name]
		if !ok {
			continue
		}
		c.AbilityRows = slices.Clone(c.AbilityRows)
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind == "triggered" && r.Purpose == nil {
				pay := pay
				r.Purpose = &protocol.PurposeView{LandfallPayoff: &pay}
				stamped++
				break
			}
		}
	}
	if stamped != 3 {
		t.Fatalf("%s: stamped %d of 3 fields", pos.ID, stamped)
	}
	pos.Input.View = view
	return pos
}

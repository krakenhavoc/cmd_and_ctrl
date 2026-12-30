package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// judged_tutor_9968_test.go is #9968's last item: judged strength
// positions from tutor windows that carry their seat's own_deck, graded
// with Config.PriceTutorCasts on and off.
//
// They were harvested by `boteval suite harvest` (which keeps the list
// since #9968) from all-heuristic arena games, seeds 3502204, 3502301 and
// 3502316, and judged blind by two judges who agreed on each.
//   - judged-15429854-180-s1: Demonic Tutor for an answer to the
//     opponent's Sheoldred. Told its list, the bot casts it; with the
//     switch off it casts Vile Entomber.
//   - judged-b0ec6ca0-1089-s1, judged-fa5d050d-442-s1: Diabolic Tutor at
//     sorcery speed is wrong while instants should stay up. With
//     PriceTutorCasts off the bot passes. With it on and #10202's
//     HoldTutorWaits off it taps out; with both on (tutor_hold.go) it
//     holds the mana again.

var judgedTutorPositions = map[string]bool{
	"judged-15429854-180-s1":  true, // PriceTutorCasts gets it right
	"judged-b0ec6ca0-1089-s1": false,
	"judged-fa5d050d-442-s1":  false,
}

func TestJudgedTutorPositionsGradePriceTutorCasts(t *testing.T) {
	var ps []Position
	for _, p := range loadStrength(t) {
		if _, ok := judgedTutorPositions[p.ID]; ok {
			if len(p.OwnDeck) == 0 {
				t.Errorf("%s carries no own_deck: PriceTutorCasts would grade at its floor", p.ID)
			}
			ps = append(ps, p)
		}
	}
	if len(ps) != len(judgedTutorPositions) {
		t.Fatalf("found %d of the %d judged tutor positions", len(ps), len(judgedTutorPositions))
	}
	ctx := context.Background()
	on := Run(ctx, ps, heuristicTier(t), RunOptions{})
	cfg := heuristic.DefaultConfig()
	cfg.PriceTutorCasts = false
	off := Run(ctx, ps, heuristic.NewWithConfig(cfg), RunOptions{})
	noWait := heuristic.DefaultConfig()
	noWait.HoldTutorWaits = false
	waits := Run(ctx, ps, heuristic.NewWithConfig(noWait), RunOptions{})
	for i, p := range ps {
		onOK, offOK := on.Results[i].Outcome == OutcomeAgree, off.Results[i].Outcome == OutcomeAgree
		if judgedTutorPositions[p.ID] {
			// The switch is what passes it: on agrees, off does not.
			if !onOK || offOK {
				t.Errorf("%s: on chose %q (agree %v), off chose %q (agree %v); want on to pass and off to miss",
					p.ID, on.Results[i].Label, onOK, off.Results[i].Label, offOK)
			}
			continue
		}
		// #10202: today's heuristic holds, as the switch off does; with
		// HoldTutorWaits off the premium taps out.
		if !onOK || !offOK {
			t.Errorf("%s: on chose %q (agree %v), off chose %q (agree %v); want both to hold",
				p.ID, on.Results[i].Label, onOK, off.Results[i].Label, offOK)
		}
		if waits.Results[i].Outcome == OutcomeAgree {
			t.Errorf("%s: with HoldTutorWaits off the bot chose %q, a judged answer; the position no longer shows #10202", p.ID, waits.Results[i].Label)
		}
	}
}

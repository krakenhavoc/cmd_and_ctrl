package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// row_blocker_test.go is #7008: a priced row of a creature's own that
// does not tap it was still charged the flat tappedBlocker. Ant Queen's
// "{1}{G}: Create a 1/1 green Insect creature token." priced 0.50 for
// the token less 0.30 for a blocker it never taps, under the 0.25 pass
// bar, and was offered 88 times in 228 precon games without a use.

const antQueenLabel = "{1}{G}: Create a 1/1 green Insect creature token."

func antQueen(id string, purposed bool) protocol.CardView {
	c := creature(id, 0, "Ant Queen", 5, 5)
	c.ManaCost = "{3}{G}{G}"
	var pv *protocol.PurposeView
	if purposed {
		pv = &protocol.PurposeView{Tokens: 1, CreatureTokens: 1}
	}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: antQueenLabel, Purpose: pv}}
	return c
}

// antQueenBoard is seat 0 in its own postcombat main phase with the
// Queen untapped and two Forests to spend.
func antQueenBoard(t *testing.T, step string, purposed bool) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(forests(2, 40), antQueen(cardID(1), purposed))...), withTurn(6, 0, step))
	v.Turn.PriorityHolder = 0
	m := activateMove(t, 0, cardID(1), "Ant Queen: "+antQueenLabel, &legal.MoveCost{})
	return input(0, v, passMove(0), m)
}

// With mana nothing else wants, the Queen makes her Insect: the row
// leaves her untapped, so she still blocks.
func TestAntQueenMakesATokenWithSpareMana(t *testing.T) {
	for _, step := range []string{"precombat_main", "postcombat_main"} {
		in := antQueenBoard(t, step, true)
		d := decide(t, heuristic.New(), in)
		t.Logf("%s: token %.2f, chose %q (%s)", step, rankValue(t, heuristic.New(), in, in.Moves[1].Label), in.Moves[d.Index].Label, d.Reason)
		if d.Index != 1 {
			t.Errorf("%s: the heuristic chose %q (%s), want the token", step, in.Moves[d.Index].Label, d.Reason)
		}
	}
}

// The switch off, the row is charged the blocker again and the Queen
// passes in the first main phase, as in the 200 games; a row with no
// declared purpose keeps the flat charge either way (ADR 0126 owner
// decision 6), and so does the baseline.
func TestAntQueenRowKeepsTheBlockerChargeWithoutAPurpose(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.PurposedRowsKeepBlocker = false
	in := antQueenBoard(t, "precombat_main", true)
	if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	if d := decide(t, baseline(), in); d.Index != 0 {
		t.Errorf("baseline: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	on := rankValue(t, heuristic.New(), in, in.Moves[1].Label)
	off := rankValue(t, heuristic.NewWithConfig(cfg), in, in.Moves[1].Label)
	if diff := on - off; diff < 0.29 || diff > 0.31 {
		t.Errorf("the switch moved the row by %.2f (%.2f → %.2f), want the flat 0.30 blocker", diff, off, on)
	}
	in = antQueenBoard(t, "precombat_main", false)
	if a, b := rankValue(t, heuristic.New(), in, in.Moves[1].Label), rankValue(t, heuristic.NewWithConfig(cfg), in, in.Moves[1].Label); a != b {
		t.Errorf("no declared purpose: %.2f with the switch, %.2f without; want the same flat price", a, b)
	}
}

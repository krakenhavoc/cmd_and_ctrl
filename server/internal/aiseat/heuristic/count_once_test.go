package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// count_once_test.go is Config.CountLastOpponentOnce (#8116, ADR 0126 §4
// amendment of 2026-12-26): heads-up, ScoreEval counts the last opponent
// once.

func weightsWith(once bool) heuristic.Weights {
	cfg := heuristic.DefaultConfig()
	cfg.CountLastOpponentOnce = once
	return heuristic.NewWithConfig(cfg).Config().Weights
}

// 9900300 round 9's numbers (bot99): the bot's Strength 29.36 against the
// last opponent's 20.95, and Blasphemous Act takes 15.0 from the bot and
// 12.66 from the opponent. Counted 1.5 times the wipe reads as +3.99;
// counted once it loses 2.34, which is what it costs the bot's lead.
func TestTheLastOpponentIsCountedOnce(t *testing.T) {
	before := func(me, opp float64) map[string]*heuristic.SeatEval {
		return map[string]*heuristic.SeatEval{"me": {ID: "me", Strength: me}, "a": {ID: "a", Strength: opp}, "dead": {ID: "dead", Strength: 50, Eliminated: true}}
	}
	for _, tc := range []struct {
		once bool
		want float64
	}{{false, (29.36 - 15.0) - 1.5*(20.95-12.66) - (29.36 - 1.5*20.95)}, {true, -15.0 + 12.66}} {
		w := weightsWith(tc.once)
		got := w.ScoreEval(before(29.36-15.0, 20.95-12.66), "me") - w.ScoreEval(before(29.36, 20.95), "me")
		if !nearly(got, tc.want) {
			t.Errorf("once=%t: the wipe moved the score by %.3f, want %.3f", tc.once, got, tc.want)
		}
	}
}

// With two or more opponents the mean and the max are different seats
// (or may be), and the switch changes nothing.
func TestCountingOnceLeavesAWiderTableAlone(t *testing.T) {
	evals := map[string]*heuristic.SeatEval{"me": {ID: "me", Strength: 30}, "a": {ID: "a", Strength: 20}, "b": {ID: "b", Strength: 12}}
	on, off := weightsWith(true), weightsWith(false)
	if a, b := on.ScoreEval(evals, "me"), off.ScoreEval(evals, "me"); a != b {
		t.Errorf("three seats: %.3f with the switch, %.3f without", a, b)
	}
	want := 30 - on.OpponentMean*16 - on.OpponentMax*20
	if got := on.ScoreEval(evals, "me"); !nearly(got, want) {
		t.Errorf("three seats scored %.3f, want %.3f", got, want)
	}
}

func TestCountLastOpponentOnceIsOffInTheBaseline(t *testing.T) {
	if !heuristic.DefaultConfig().CountLastOpponentOnce {
		t.Error("DefaultConfig does not count the last opponent once")
	}
	if heuristic.BaselineConfig().CountLastOpponentOnce {
		t.Error("BaselineConfig counts the last opponent once")
	}
}

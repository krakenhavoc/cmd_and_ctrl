package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// held_sweep_pick_test.go is #10369's Config.HeldSweepKeepsCard, cut down
// from look48's seed 484801402, round 11: esper, in its own main phase,
// cast Cyclonic Rift at Tezzeret the Seeker (+3.96), and the best-pick swap
// (#6767) moved the cast onto the overload (+11.31) that #9818's sweep hold
// was keeping for the end step before its turn.

const riftAtRockLabel = "Cast Cyclonic Rift targeting Sol Ring"

// riftPickTable is riftHoldTable with a Sol Ring of seat 1's on the
// battlefield and the single-target Rift at it on offer beside the
// overload.
func riftPickTable(t *testing.T, active int, step string) aiseat.Input {
	t.Helper()
	in := riftHoldTable(t, active, step, 40, nil)
	v := in.View
	rock := artifact(cardID(400), 1, "Sol Ring")
	rock.ManaCost = "{1}"
	v.Battlefield.Cards = append(v.Battlefield.Cards, rock)
	at := castMove(t, 0, cardID(20), riftAtRockLabel, cardTarget(rock.InstanceID))
	return input(0, v, append(in.Moves, at)...)
}

func TestTheBestPickSwapLeavesAHeldSweepAlone(t *testing.T) {
	in := riftPickTable(t, 0, "precombat_main")
	off := heuristic.DefaultConfig()
	off.HeldSweepKeepsCard = false
	if d := decide(t, heuristic.NewWithConfig(off), in); chose(t, in, d) != riftOverloadLabel {
		t.Fatalf("with HeldSweepKeepsCard off chose %q (%q), want the overload through the swap: the test shows nothing", chose(t, in, d), d.Reason)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want the Rift kept for its held overload", got, d.Reason)
	}
}

// The sweep's own window lets it go, and the swap is not needed.
func TestAHeldSweepsWindowStillCastsTheOverload(t *testing.T) {
	in := riftPickTable(t, 3, "end")
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != riftOverloadLabel {
		t.Errorf("chose %q (%q), want the overload in the end step before the bot's turn", got, d.Reason)
	}
}

func TestBaselineSwapsOntoAHeldSweep(t *testing.T) {
	if heuristic.BaselineConfig().HeldSweepKeepsCard || !heuristic.DefaultConfig().HeldSweepKeepsCard {
		t.Error("HeldSweepKeepsCard is a default-on switch the baseline leaves off")
	}
}

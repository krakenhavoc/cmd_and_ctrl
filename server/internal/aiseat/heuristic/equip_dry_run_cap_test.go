package heuristic_test

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_dry_run_cap_test.go pins #9944's Config.CapEquipDryRuns
// (equip_dry_run_cap.go): one decision dry-runs as many equip moves as fit
// in three full runs at the base run's cost, at least three and at most
// eight, the hardest-hitting new hosts first, and the rest are moves with no
// dry run.

func capPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CapEquipDryRuns = on
	return heuristic.NewWithConfig(cfg)
}

// capBoard is hasteMoveBoard with n summoning-sick fliers of power 2 to n+1,
// the smallest first: Lightning Greaves on Edgar Markov, who stays home for
// the opponent's Craw Wurm, and fliers the planner sends once one of them
// has haste. wide more 1/1 fliers, not sick, attack from the board as it
// stands, so each dry run declares them all.
func capBoard(n, wide int) (protocol.GameView, []string) {
	bf := []protocol.CardView{
		creature(cardID(1), 0, "Edgar Markov", 5, 5, keywords("first strike", "haste", "shroud")),
		staticGreaves(cardID(3), 0, attachedToCard(cardID(1))),
		creature(cardID(30), 1, "Craw Wurm", 6, 6),
		land(cardID(10), 0),
	}
	var fliers []string
	for i := range n {
		id := cardID(40 + i)
		bf = append(bf, creature(id, 0, "Flier", i+2, i+2, keywords("flying"), sick()))
		fliers = append(fliers, id)
	}
	for i := range wide {
		bf = append(bf, creature(cardID(60+i), 0, "Bird", 1, 1, keywords("flying")))
	}
	return newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(200))},
		withBattlefield(bf...), withTurn(7, 0, "precombat_main")), fliers
}

func capInput(t *testing.T, n, wide int) aiseat.Input {
	v, fliers := capBoard(n, wide)
	in := input(0, v, passMove(0))
	for _, id := range fliers {
		in.Moves = append(in.Moves, equipMove(t, 0, cardID(3), id))
	}
	return in
}

func capReasons(p *heuristic.Policy, in aiseat.Input) map[int]string {
	out := map[int]string{}
	for _, c := range p.Rank(context.Background(), in) {
		out[c.Index] = c.Reason
	}
	return out
}

const noProvenGain = "no proven gain"

// Six moves on a small board: the base run declares nothing, so every move
// keeps its dry run, as with the switch off.
func TestEquipDryRunCapLeavesASmallBoardAlone(t *testing.T) {
	in := capInput(t, 6, 0)
	on, off := capReasons(capPolicy(true), in), capReasons(capPolicy(false), in)
	for i := 1; i <= 6; i++ {
		if on[i] != off[i] {
			t.Errorf("move %d: capped %q, uncapped %q; a cheap board keeps every run", i, on[i], off[i])
		}
	}
	if strings.Contains(off[6], noProvenGain) {
		t.Errorf("uncapped, the 7/7's move: %q; the planner should send it, or the test shows nothing", off[6])
	}
}

// Six moves beside fourteen 1/1 fliers the base run sends: each run costs
// fifteen declarations, so three moves get one. They are the three biggest
// new hosts, though they come last in the move order; the 3/3's and the
// 4/4's moves are judged with none. The pick is one of the three. (#10297:
// with fifteen the wide swings the runs price put the work cap below three;
// TestEquipDryRunWorkCapCountsWideSwings has that board.)
func TestEquipDryRunCapRunsTheHardestHittersFirst(t *testing.T) {
	in := capInput(t, 6, 14)
	on, off := capReasons(capPolicy(true), in), capReasons(capPolicy(false), in)
	for i := 2; i <= 6; i++ {
		if strings.Contains(off[i], noProvenGain) {
			t.Fatalf("uncapped, move %d: %q; the planner should send the %d/%d, or the test shows nothing", i, off[i], i+1, i+1)
		}
		capped := i <= 3
		if got := strings.Contains(on[i], noProvenGain); got != capped {
			t.Errorf("capped, move %d (a %d/%d): %q; want no dry run = %v", i, i+1, i+1, on[i], capped)
		}
	}
	if got := decide(t, capPolicy(true), in); got.Index < 4 {
		t.Errorf("capped, chose %d (%s); want the Greaves on a flier that had its dry run", got.Index, got.Reason)
	}
}

// TestEquipDryRunWorkCapCountsWideSwings is #10297 on the board above with
// fifteen 1/1 fliers: each run prices about n² wide swings of sixteen
// attackers, and with them on the meter (equip_dry_run_cap.go) the base run
// reads past a third of equipDryRunWork. So two moves get a run, not the
// three sixteen declarations would allow, and they are still the hardest
// hitters: the 6/6's and the 7/7's.
func TestEquipDryRunWorkCapCountsWideSwings(t *testing.T) {
	in := capInput(t, 6, 15)
	on := capReasons(capPolicy(true), in)
	for i := 1; i <= 6; i++ {
		capped := i <= 4
		if got := strings.Contains(on[i], noProvenGain); got != capped {
			t.Errorf("capped, move %d (a %d/%d): %q; want no dry run = %v", i, i+1, i+1, on[i], capped)
		}
	}
	if got := decide(t, capPolicy(true), in); got.Index < 5 {
		t.Errorf("capped, chose %d (%s); want the Greaves on a flier that had its dry run", got.Index, got.Reason)
	}
}

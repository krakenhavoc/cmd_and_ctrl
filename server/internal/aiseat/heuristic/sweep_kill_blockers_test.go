package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_kill_blockers_test.go pins Config.SweepStopsKillKeepsBlockers
// (#10079, judged134): seed 13410401, round 9, cut down to Wrath of God.
// At 8 life the bot has two untapped walls. The next seat has an
// indestructible 9/9 that either wall chumps; the seat after it has five
// 3/3s, 9 through the two walls. The wrath stops the 3/3s, takes the walls,
// and leaves the 9/9 lethal a turn sooner.

func keepsBlockersInput(t *testing.T, feederIndestructible bool) aiseat.Input {
	t.Helper()
	mine := []protocol.CardView{
		creature(cardID(20), 0, "Wall", 0, 4),
		creature(cardID(21), 0, "Wall", 0, 4),
	}
	var opts []cardOpt
	if feederIndestructible {
		opts = append(opts, keywords("indestructible"))
	}
	foes := []protocol.CardView{creature(cardID(10), 1, "Carrion Feeder", 9, 9, opts...)}
	for i := 0; i < 5; i++ {
		foes = append(foes, creature(cardID(11+i), 2, "Raccoon", 3, 3))
	}
	return stopsKillInput(t, 8, mine, foes...)
}

func keepsBlockersPick(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.SweepStopsKillKeepsBlockers = on
	// #8130's reserve share also casts a wipe in front of a lethal board;
	// off here, as in sweep_stops_kill_test.go.
	cfg.WipeReserveUnderPressure = false
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v: %s", on, d.Reason)
	return chose(t, in, d)
}

func TestAWipeThatOpensAnEarlierSeatsKillStopsNothing(t *testing.T) {
	in := keepsBlockersInput(t, true)
	if got := keepsBlockersPick(t, true, in); got == "Wrath of God" {
		t.Errorf("the wrath takes both walls and leaves the 9/9 lethal: cast %q", got)
	}
	if got := keepsBlockersPick(t, false, in); got != "Wrath of God" {
		t.Errorf("switch off: cast %q; the test no longer shows the difference", got)
	}
	if heuristic.BaselineConfig().SweepStopsKillKeepsBlockers {
		t.Fatal("BaselineConfig must leave SweepStopsKillKeepsBlockers off")
	}
	if !heuristic.DefaultConfig().SweepStopsKillKeepsBlockers {
		t.Fatal("DefaultConfig must turn SweepStopsKillKeepsBlockers on")
	}
}

// When the wipe takes the earlier seat's creature too, nothing is opened:
// the bonus stands under the switch.
func TestAWipeThatTakesEveryAttackerStillStopsTheKill(t *testing.T) {
	in := keepsBlockersInput(t, false)
	if on, off := keepsBlockersPick(t, true, in), keepsBlockersPick(t, false, in); on != "Wrath of God" || off != on {
		t.Errorf("a wrath that takes every attacker: on %q, off %q, want the wipe both ways", on, off)
	}
}

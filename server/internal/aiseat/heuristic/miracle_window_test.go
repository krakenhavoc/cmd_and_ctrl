package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// miracle_window_test.go is #7970's Config.MiracleWindowCloses
// (miracle_window.go): a miracle cast is made in the window that offers
// it. Each test fails with the switch off.

func noMiracleWindow() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.MiracleWindowCloses = false
	return heuristic.NewWithConfig(c)
}

// judged64 T1-13 (seed 6464100, turn 19): Aminatou, Veil Piercer's
// granted miracle offered Cramped Vents for {B} in the draw step, and the
// wait-for-the-main-phase gate held it, though the main phase offers only
// the full cost. The printed miracle was already let go (#6700).
func TestAGrantedMiracleIsCastInTheDrawStep(t *testing.T) {
	const cast = "Cast Big Dragon (Miracle {R} (Aminatou, Veil Piercer))"
	dragon := bigSpell(cardID(20))
	move := withMana(withParam(t, castMove(t, 0, dragon.InstanceID, cast), "alternative_cost", "granted-miracle"), "{R}")
	in := handTable(dragon, nil, move, onStep("draw"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("chose %q, want the granted miracle cast", got)
	}
	d := decide(t, noMiracleWindow(), in)
	if got := chose(t, in, d); got != passIt || !strings.HasPrefix(d.Reason, "wait for the main phase") {
		t.Errorf("with MiracleWindowCloses off chose %q (%q), want the gate's pass: the test shows nothing", got, d.Reason)
	}
}

// judged64 (seed 6464104, turn 20): the bot held Stroke of Midnight for an
// opponent's turn, and the hold's pass dropped Soaring Lightbringer's {W}
// miracle cast offered beside it, whose mana the held card wanted. Here
// the held card is Terminate and the miracle is a granted {R} Abrade on
// the only red source: the pass keeps Terminate, but the Abrade is
// offered now or never.
func TestAMiracleCastBeforeAHoldsPass(t *testing.T) {
	in := heldTerminateTable(t, 3)
	in.Moves[2] = withMana(withParam(t, in.Moves[2], "alternative_cost", "granted-miracle"), "{R}")
	checkMiracleBeforeHold(t, in, "Abrade Bident")
}

func checkMiracleBeforeHold(t *testing.T, in aiseat.Input, label string) {
	t.Helper()
	d := decide(t, noMiracleWindow(), in)
	if got := chose(t, in, d); got != passIt || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
		t.Fatalf("with MiracleWindowCloses off chose %q (%q), want the hold's pass: the test shows nothing", got, d.Reason)
	}
	held := d.Reason
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != label {
		t.Fatalf("chose %q (%q), want %q before the hold", got, d.Reason, label)
	}
	if !strings.HasSuffix(d.Reason, held) {
		t.Errorf("reason %q does not keep the hold's %q", d.Reason, held)
	}
}

package suite

import (
	"context"
	"reflect"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// issue7616Positions are #7616's windows, each with the one switch that
// answers it (heuristic/main_phase_casts.go; the last is #7733's,
// heuristic/flash_hold_rest.go).
var issue7616Positions = map[string]string{
	"judged-09c63e31-2207-s1": "FreeCastFirst",
	"judged-12fdc3bf-1498-s1": "HoldOnLastingMana",
	"judged-1e5fffe2-894-s3":  "RemovalPastCounter",
	"judged-4e55b92c-272-s1":  "FlashHoldCastsTheRest",
}

func choice(t *testing.T, p Position, off string) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	if off != "" {
		reflect.ValueOf(&cfg).Elem().FieldByName(off).SetBool(false)
	}
	d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), p.Input)
	if err != nil {
		t.Fatal(err)
	}
	return p.Input.Moves[d.Index].Label
}

// TestMainPhaseCastsAreMade pins #7616: each position is answered as
// judged, and missed with its switch off.
func TestMainPhaseCastsAreMade(t *testing.T) {
	found := 0
	for _, p := range loadStrength(t) {
		sw, ok := issue7616Positions[p.ID]
		if !ok {
			continue
		}
		found++
		accepted := func(label string) bool {
			for _, m := range p.Expected.Accept {
				if m.Label == label {
					return true
				}
			}
			return false
		}
		if got := choice(t, p, ""); !accepted(got) {
			t.Errorf("%s: today's heuristic chose %q", p.ID, got)
		}
		if got := choice(t, p, sw); accepted(got) {
			t.Errorf("%s: without %s it still chose %q; the switch is not what fixes it", p.ID, sw, got)
		}
	}
	if found != len(issue7616Positions) {
		t.Fatalf("found %d of the %d #7616 positions in %s", found, len(issue7616Positions), strengthDir)
	}
}

// TestDigThroughTimeWaitsOnlyForTheStack is judged-da4e49c6-1196-s2, whose
// label casts Dig Through Time with an opponent's trigger on the stack.
// The bot waits for the trigger (it gets priority again, CR 117.3b), and
// casts the spell once the stack is empty. It never did before #7616.
func TestDigThroughTimeWaitsOnlyForTheStack(t *testing.T) {
	const dig = "Cast Dig Through Time delving 6"
	p, err := LoadFile(strengthDir + "/judged-da4e49c6-1196-s2.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	if got := choice(t, p, ""); got != "Pass priority" {
		t.Errorf("with the trigger on the stack it chose %q", got)
	}
	p.Input.View.StackItems = nil
	if got := choice(t, p, ""); got != dig {
		t.Errorf("with the stack empty it chose %q, want %q", got, dig)
	}
	if got := choice(t, p, "DelveIsLeftover"); got == dig {
		t.Error("it is cast with DelveIsLeftover off too: the test shows nothing")
	}
}

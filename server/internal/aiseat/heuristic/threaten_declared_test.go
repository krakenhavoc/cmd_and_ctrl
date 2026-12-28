package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// threaten_declared_test.go is Config.DeclaredThreatensAreBrief (#9417) on
// the windows of arena seed 9410031, turn 8: Hideous Taskmaster's cast
// trigger with the opponents at 3, 1 and 24 life. The recorded row declared
// nothing, so what the catalog now declares is added.

func taskmasterWindow(t *testing.T, name string) aiseat.Input {
	t.Helper()
	in := loadTestdataInput(t, "testdata/"+name+".json.gz")
	src := in.View.PendingChoices[0].Source
	for i := range in.View.Stack.Cards {
		if c := &in.View.Stack.Cards[i]; c.InstanceID == src {
			c.AbilityRows[0].Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Threatens: true}}}
			return in
		}
	}
	t.Fatal("Hideous Taskmaster is not on the stack")
	return in
}

func TestTaskmasterTakesTheUntappedBlocker(t *testing.T) {
	off := func(c *Config) { c.DeclaredThreatensAreBrief = false }
	for _, tc := range []struct{ window, first, want string }{
		{"9417-taskmaster-follower", "targeting Kiora's Follower", "targeting Aberrant"},
		{"9417-taskmaster-jolrael", "targeting Jolrael, Mwonvuli Recluse", "targeting Wildsear, Scouring Maw"},
	} {
		in := taskmasterWindow(t, tc.window)
		if got := windowPick(t, in, off); !strings.HasSuffix(got, tc.first) {
			t.Errorf("%s: with the switch off chose %q; the test shows no difference", tc.window, got)
		}
		if got := windowPick(t, in, nil); !strings.HasSuffix(got, tc.want) {
			t.Errorf("%s: chose %q, want the 6/6 %s", tc.window, got, tc.want)
		}
	}
}

// A row that declares nothing is still read by its label: a lasting steal
// from an opponent who dies this turn buys nothing.
func TestALastingStealFromTheDyingStaysWorthless(t *testing.T) {
	in := loadTestdataInput(t, "testdata/9417-taskmaster-follower.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	ch := &in.View.PendingChoices[0]
	aberrant := bfCard(t, in, "Aberrant")
	if v, ok := p.triggerTargetValue(st, ch, []targetRef{{Kind: "card", ID: aberrant.InstanceID}}); !ok || v != 0 {
		t.Errorf("a lasting steal from a dying opponent is worth %.2f (priced %v), want 0", v, ok)
	}
}

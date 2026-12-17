package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_hold_test.go is Config.HoldRemovalThroughStack: held instant
// removal stays held through an opponent's stack item that does not
// target its pick.

func removalOnStackOff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldRemovalThroughStack = false
	return heuristic.NewWithConfig(c)
}

// theirItem puts an opponent's spell on the stack; target, when set, is
// the card it targets.
func theirItem(name, target string) func(*protocol.GameView) {
	return func(v *protocol.GameView) {
		c := spell(cardID(30), 1, name, "{1}{G}")
		item := protocol.StackItemView{ID: "item-30", Kind: "spell", Controller: seatID(1).String(), SourceCardID: c.InstanceID}
		if target != "" {
			item.Targets = []protocol.TargetRefView{{Kind: "card", ID: target}}
		}
		withStack(c)(v)
		withStackItems(item)(v)
	}
}

func TestHeldRemovalWaitsThroughAnUnrelatedStackItem(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target string
		hold   bool
	}{
		// A creature spell, a draw spell, a fetch land's search: the
		// Mortify answers none of them, and the creature may be the better
		// target once it resolves.
		{"an opponent's creature spell", "", true},
		// An Aura or a pump on the Ogre: removing the Ogre now leaves the
		// spell without its target.
		{"an opponent's spell targeting the Ogre", cardID(1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := holdTable(t, 1, "precombat_main", theirItem("Rancor", tc.target))
			if got := chose(t, in, decide(t, removalOnStackOff(), in)); got != label {
				t.Fatalf("with the switch off the heuristic chose %q, want %q: the test shows nothing", got, label)
			}
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.hold {
				if got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
					t.Errorf("chose %q (%q), want a pass that holds the removal", got, d.Reason)
				}
				return
			}
			if got != label {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
			}
		})
	}
}

func TestBaselineReleasesRemovalForAnyStackItem(t *testing.T) {
	if heuristic.BaselineConfig().HoldRemovalThroughStack {
		t.Error("BaselineConfig holds removal through the stack; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().HoldRemovalThroughStack {
		t.Error("DefaultConfig releases held removal for any opponent's stack item")
	}
}

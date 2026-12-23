package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_fresh_haste_internal_test.go is Config.EquipKeepsFreshHaste (#3615
// judged33): Swiftfoot Boots on Archmage Emeritus, cast this turn, stays
// there before the attack instead of moving to Liberator, Urza's
// Battlethopter and back.

const judgedBootsLoop = "judged-cfe6fd3e-2720-s3"

func TestBootsStayOnTheCreatureTheyHaste(t *testing.T) {
	in := loadStrengthPosition(t, judgedBootsLoop)
	label := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		if d.Index < 0 {
			return "decline"
		}
		return in.Moves[d.Index].Label
	}
	if got := label(DefaultConfig()); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep Swiftfoot Boots on the fresh Archmage Emeritus", got)
	}
	off := DefaultConfig()
	off.EquipKeepsFreshHaste = false
	if got := label(off); got != "Swiftfoot Boots: Equip {1} targeting Liberator, Urza's Battlethopter" {
		t.Errorf("with EquipKeepsFreshHaste off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// The guard reads the host and the target: Emeritus entered this turn and
// is hasted by the Boots, Liberator did not enter this turn.
func TestHostNeedsHasteReadsTheBoard(t *testing.T) {
	in := loadStrengthPosition(t, judgedBootsLoop)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	boots, emeritus, liberator := findBF(t, st, "Swiftfoot Boots"), findBF(t, st, "Archmage Emeritus"), findBF(t, st, "Liberator, Urza's Battlethopter")
	if !st.hostNeedsHaste(boots, emeritus, liberator) {
		t.Error("Boots on the fresh Emeritus should read as needed for its attack")
	}
	if st.hostNeedsHaste(boots, liberator, emeritus) {
		t.Error("Liberator did not enter this turn; it does not need the Boots' haste")
	}
}

func findBF(t *testing.T, st *state, name string) *protocol.CardView {
	t.Helper()
	for _, c := range st.bf {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("%s is not on the battlefield", name)
	return nil
}

package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shroud_window_internal_test.go is Config.RemovalBeforeShroud (#3615
// judged33): removal at a creature that an opponent's equip on the stack
// is about to give shroud clears PassThreshold.

// judgedGreaves is the judged window: an opponent's Lightning Greaves
// equip onto Atraxa, Praetors' Voice on the stack, and the bot, at 7 life,
// holding Go for the Throat and Infernal Grasp.
const judgedGreaves = "judged-bff0022b-2888-s1"

func TestRemovalGoesBeforeGreavesGivesShroud(t *testing.T) {
	in := loadStrengthPosition(t, judgedGreaves)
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
	if got := label(DefaultConfig()); got != "Cast Go for the Throat targeting Atraxa, Praetors' Voice" {
		t.Errorf("the heuristic chose %q, want Go for the Throat at Atraxa before the Greaves equip resolves", got)
	}
	off := DefaultConfig()
	off.RemovalBeforeShroud = false
	// #8587: at 7 life Atraxa's 4 in the air is a burn spell or a pump
	// short of lethal, which prices her removal now as well.
	off.OneDrawFromLethal = false
	// #9512 (commander_away.go): and Atraxa, cast four times, is twelve
	// mana from coming back.
	off.CommanderCapCountsTax = false
	if got := label(off); got != "Pass priority" {
		t.Errorf("with RemovalBeforeShroud off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Only Atraxa is about to get shroud; the bot's other targets are not.
func TestOnlyTheEquipTargetIsAboutToBeShrouded(t *testing.T) {
	in := loadStrengthPosition(t, judgedGreaves)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	got := st.aboutToShroud()
	if len(got) != 1 || st.bf[got[0]] == nil || st.bf[got[0]].Name != "Atraxa, Praetors' Voice" {
		t.Fatalf("aboutToShroud = %v, want Atraxa alone", got)
	}
	for _, m := range in.Moves {
		want := m.Label == "Cast Go for the Throat targeting Atraxa, Praetors' Voice" ||
			m.Label == "Cast Infernal Grasp targeting Atraxa, Praetors' Voice" ||
			m.Label == "Cast Go for the Throat (Casualty 1) (sacrificing The Ur-Dragon) targeting Atraxa, Praetors' Voice" ||
			m.Label == "Cast Infernal Grasp (Casualty 1) (sacrificing The Ur-Dragon) targeting Atraxa, Praetors' Voice"
		if got := p.beforeShroud(st, m); got != want {
			t.Errorf("beforeShroud(%q) = %v, want %v", m.Label, got, want)
		}
	}
}

// An Equipment that grants no shroud or hexproof (a +2/+0 sword) on the
// stack leaves the bar alone.
func TestAnEquipWithoutShroudKeepsTheInstantBar(t *testing.T) {
	sword := protocol.CardView{
		TypeLine:    "Artifact — Equipment",
		AbilityRows: []protocol.AbilityRowView{{Kind: "static", Label: "Equipped creature gets +2/+0."}},
	}
	if grantsUntargetable(&sword) {
		t.Error("a +2/+0 Equipment read as granting shroud")
	}
	boots := protocol.CardView{
		TypeLine:    "Artifact — Equipment",
		AbilityRows: []protocol.AbilityRowView{{Kind: "static", Label: "Equipped creature has hexproof and haste."}},
	}
	if !grantsUntargetable(&boots) {
		t.Error("Swiftfoot Boots not read as granting hexproof")
	}
}

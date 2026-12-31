package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// greavesEquipWindow is look51's seed 510001402, round 10, seq 1970
// (#10417): wubrg-dragons holds Cyclonic Rift with 7 mana open in
// orzhov-aristocrats' precombat main, two turns before its untap, while
// orzhov's Lightning Greaves Equip {0} at its own Kynaios and Tiro of
// Meletis is on the stack.
func greavesEquipWindow(t *testing.T) aiseat.Input {
	t.Helper()
	in := loadWindow(t, "look51-rift-greaves-equip")
	if len(in.View.StackItems) != 1 || in.View.StackItems[0].Label != "Equip {0}" {
		t.Fatalf("stack: %+v", in.View.StackItems)
	}
	return in
}

// On develop the overload went in answer to the Equip.
func TestAShroudEquipDoesNotReleaseAHeldSweep(t *testing.T) {
	if got := decideLabel(t, DefaultConfig(), greavesEquipWindow(t)); got != "Pass priority" {
		t.Errorf("chose %q, want the Rift held for the end step before wubrg's turn", got)
	}
	off := DefaultConfig()
	off.HoldThroughEquip = false
	if got := decideLabel(t, off, greavesEquipWindow(t)); got != riftOverloadLabel {
		t.Errorf("switch off: chose %q, want %q", got, riftOverloadLabel)
	}
}

// An Equip that grants indestructible, or one aimed at another player's
// creature, still lets it go as before.
func TestAnIndestructibleOrForeignEquipStillReleasesTheSweep(t *testing.T) {
	in := greavesEquipWindow(t)
	it := &in.View.StackItems[0]
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.InstanceID == it.SourceCardID {
			for j := range c.AbilityRows {
				if c.AbilityRows[j].Kind == "static" {
					c.AbilityRows[j].Label = "Equipped creature has indestructible."
				}
			}
			c.KeywordGrants = nil
		}
	}
	st := NewWithConfig(DefaultConfig()).newState(in)
	if st.sweepSkipsEquip(DefaultConfig(), &st.view.StackItems[0]) {
		t.Error("indestructible Equip skipped, want it a reason")
	}

	in = greavesEquipWindow(t)
	it = &in.View.StackItems[0]
	for _, c := range in.View.Battlefield.Cards {
		if c.Controller != it.Controller && isCreature(&c) {
			it.Targets[0].ID = c.InstanceID
			break
		}
	}
	st = NewWithConfig(DefaultConfig()).newState(in)
	if st.sweepSkipsEquip(DefaultConfig(), &st.view.StackItems[0]) {
		t.Error("Equip at another player's creature skipped, want it left to #6719")
	}
}

const riftOverloadLabel = "Cast Cyclonic Rift (Overload {6}{U})"

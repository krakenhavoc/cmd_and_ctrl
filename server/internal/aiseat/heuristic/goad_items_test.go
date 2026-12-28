package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_items_test.go is Config.GoadItemsNoThreat (#9789, judged121): seed
// 12110200, round 8. Nelly Borca attacks and her trigger, "suspect target
// creature, then goad all suspected creatures", targets the bot's tapped
// Sheoldred, Whispering One. Read as removal, it made the bot sacrifice
// Sheoldred to Deadly Dispute in response. The recorded row declared
// nothing, so what the catalog now declares (TargetPurpose.Goads) is added.

const nellyAccuseLabel = "Nelly Borca — suspect target creature, then goad all suspected creatures"

func nellyWindow(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	in := loadTestdataInput(t, "testdata/9789-sheoldred-under-nelly.json.gz")
	if !declared {
		return in
	}
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if !strings.HasPrefix(c.Name, "Nelly Borca") {
			continue
		}
		for j := range c.AbilityRows {
			if c.AbilityRows[j].Label == nellyAccuseLabel {
				c.AbilityRows[j].Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Goads: true}}}
				return in
			}
		}
	}
	t.Fatal("Nelly Borca's attack trigger is not on the battlefield")
	return in
}

func TestNellysGoadIsNoReasonToSacrificeSheoldred(t *testing.T) {
	const fed = "Cast Deadly Dispute (sacrificing Sheoldred, Whispering One)"
	off := func(c *Config) { c.GoadItemsNoThreat = false }
	if got := windowPick(t, nellyWindow(t, true), off); got != fed {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	if got := windowPick(t, nellyWindow(t, false), nil); got != fed {
		t.Errorf("with nothing declared chose %q; the switch should read only the declaration", got)
	}
	if got := windowPick(t, nellyWindow(t, true), nil); strings.Contains(got, "sacrificing Sheoldred") {
		t.Errorf("chose %q: a suspect and a goad take nothing away", got)
	}
}

func TestGoadsOnlyItemReadsTheDeclaration(t *testing.T) {
	for _, declared := range []bool{false, true} {
		in := nellyWindow(t, declared)
		st := NewWithConfig(DefaultConfig()).newState(in)
		var nelly *protocol.StackItemView
		for i := range in.View.StackItems {
			if it := &in.View.StackItems[i]; it.Label == nellyAccuseLabel {
				nelly = it
			}
		}
		if nelly == nil {
			t.Fatal("Nelly Borca's trigger is not on the stack")
		}
		if got := st.goadsOnlyItem(nelly); got != declared {
			t.Errorf("declared %v: goadsOnlyItem = %v", declared, got)
		}
	}
}

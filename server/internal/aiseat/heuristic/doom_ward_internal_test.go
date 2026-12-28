package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doom_ward_internal_test.go pins #9176's read: a spell or an ability waits
// only for a ward trigger above it that names it, and never when it can't
// be countered.
func TestDoomWaitsReadsOrderAndUncounterable(t *testing.T) {
	ward := protocol.StackItemView{ID: "ward", Kind: "triggered", Controller: "me", CountersItem: "removal"}
	other := protocol.StackItemView{ID: "ward", Kind: "triggered", Controller: "me", CountersItem: "another"}
	bears := &protocol.CardView{InstanceID: "bears", Controller: "me", TypeLine: "Creature — Bear"}
	for _, tc := range []struct {
		name      string
		kind      string
		above     bool
		trigger   protocol.StackItemView
		off, cant bool
		waits     bool
	}{
		{name: "a spell under its ward", kind: "spell", above: true, trigger: ward, waits: true},
		{name: "an ability under its ward", kind: "activated", above: true, trigger: ward, waits: true},
		{name: "switch off", kind: "spell", above: true, trigger: ward, off: true},
		{name: "ward below", kind: "spell", trigger: ward},
		{name: "ward against another item", kind: "spell", above: true, trigger: other},
		{name: "can't be countered", kind: "spell", above: true, trigger: ward, cant: true},
	} {
		removal := protocol.StackItemView{ID: "removal", SourceCardID: "src", Kind: tc.kind, Controller: "opp", CantBeCountered: tc.cant,
			Targets: []protocol.TargetRefView{{Kind: "card", ID: "bears"}}}
		items := []protocol.StackItemView{tc.trigger, removal}
		at := 1
		if tc.above {
			items, at = []protocol.StackItemView{removal, tc.trigger}, 0
		}
		st := &state{me: "me", view: &protocol.GameView{StackItems: items}, doomWaitsForWard: !tc.off,
			stack: map[string]*protocol.CardView{"src": {InstanceID: "src", Purpose: &protocol.PurposeView{RemovesByExile: true}}}}
		if got := st.doomWaits(at); got != tc.waits {
			t.Errorf("%s: waits %v, want %v", tc.name, got, tc.waits)
		}
		if got := st.targetedByAnOpponent("bears"); got == tc.waits {
			t.Errorf("%s: targetedByAnOpponent %v", tc.name, got)
		}
		if got := NewWithConfig(DefaultConfig()).exiledAnyway(st, bears); tc.kind == "spell" && got == tc.waits {
			t.Errorf("%s: exiledAnyway %v", tc.name, got)
		}
		if got := st.itemDooms(&items[at], bears); got == tc.waits {
			t.Errorf("%s: itemDooms %v", tc.name, got)
		}
	}
}

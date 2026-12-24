package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doom_countered_internal_test.go pins #7855's read: a spell is countered
// on the stack only by an item above it that names it, and never when it
// can't be countered.
func TestCounteredOnStackReadsOrderAndUncounterable(t *testing.T) {
	swords := protocol.StackItemView{ID: "swords", SourceCardID: "swords", Kind: "spell", Controller: "opp",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: "bears"}}}
	chalice := protocol.StackItemView{ID: "trig", Kind: "triggered", Controller: "opp2", CountersSpell: "swords"}
	for _, tc := range []struct {
		name  string
		items []protocol.StackItemView
		on    bool
		uncnt bool
		want  bool
	}{
		{"trigger above", []protocol.StackItemView{swords, chalice}, true, false, true},
		{"switch off", []protocol.StackItemView{swords, chalice}, false, false, false},
		{"trigger below", []protocol.StackItemView{chalice, swords}, true, false, false},
		{"can't be countered", []protocol.StackItemView{swords, chalice}, true, true, false},
	} {
		items := append([]protocol.StackItemView(nil), tc.items...)
		for i := range items {
			if items[i].ID == "swords" {
				items[i].CantBeCountered = tc.uncnt
			}
		}
		st := &state{me: "me", view: &protocol.GameView{StackItems: items}, doomSkipsCountered: tc.on}
		got := false
		for i := range items {
			if items[i].ID == "swords" {
				got = st.counteredOnStack(i)
				if st.targetedByAnOpponent("bears") == got {
					t.Errorf("%s: targetedByAnOpponent disagrees with counteredOnStack (%v)", tc.name, got)
				}
			}
		}
		if got != tc.want {
			t.Errorf("%s: countered %v; want %v", tc.name, got, tc.want)
		}
	}
}

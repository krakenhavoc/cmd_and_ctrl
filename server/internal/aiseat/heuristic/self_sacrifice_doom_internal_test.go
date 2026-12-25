package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_sacrifice_doom_internal_test.go reads #7963's triggers directly.
func TestSelfSacrificedReadsItsPayment(t *testing.T) {
	const me, them = "seat-a", "seat-b"
	monument := &protocol.CardView{InstanceID: "monument", Name: "Eldrazi Monument", TypeLine: "Artifact", Controller: them,
		Purpose: &protocol.PurposeView{UpkeepSacrificesSelfWithoutCreature: true}}
	elves := &protocol.CardView{InstanceID: "elves", Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", Controller: them}
	mine := &protocol.CardView{InstanceID: "bears", Name: "Grizzly Bears", TypeLine: "Creature — Bear", Controller: me}
	fader := &protocol.CardView{InstanceID: "fader", Name: "Blastoderm", TypeLine: "Creature — Beast", Controller: them}
	monumentItem := protocol.StackItemView{Kind: "triggered", SourceCardID: "monument", Controller: them,
		Label:       "Eldrazi Monument — sacrifice a creature; if you can't, sacrifice this artifact",
		AbilityText: "At the beginning of your upkeep, sacrifice a creature. If you can't, sacrifice this artifact."}
	fadeItem := protocol.StackItemView{Kind: "triggered", SourceCardID: "fader", Controller: them,
		Label: "Fading — remove a fade counter from it; if you can't, sacrifice it"}
	echoer := &protocol.CardView{InstanceID: "echoer", Name: "Deranged Hermit", TypeLine: "Creature — Elf", Controller: them}
	echoItem := protocol.StackItemView{Kind: "triggered", SourceCardID: "echoer", Controller: them,
		Label: "Echo — sacrifice it unless you pay its echo cost"}
	for _, tc := range []struct {
		name string
		bf   []*protocol.CardView
		it   protocol.StackItemView
		c    *protocol.CardView
		fade int
		want bool
	}{
		{"monument, no creature on its side", []*protocol.CardView{monument, mine}, monumentItem, monument, 0, true},
		{"monument, a creature to sacrifice", []*protocol.CardView{monument, elves}, monumentItem, monument, 0, false},
		{"monument, off: another permanent", []*protocol.CardView{monument, elves}, monumentItem, elves, 0, false},
		{"fading, no counter left", []*protocol.CardView{fader}, fadeItem, fader, 0, true},
		{"fading, a counter left", []*protocol.CardView{fader}, fadeItem, fader, 1, false},
		{"echo declares nothing", []*protocol.CardView{echoer}, echoItem, echoer, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := &state{bf: map[string]*protocol.CardView{}, stackSelfSacrifice: true}
			for _, c := range tc.bf {
				st.bf[c.InstanceID] = c
			}
			fader.Counters = map[string]int{"fade": tc.fade}
			if got := st.selfSacrificed(&tc.it, tc.c); got != tc.want {
				t.Errorf("selfSacrificed = %v, want %v", got, tc.want)
			}
			st.stackSelfSacrifice = false
			if st.selfSacrificed(&tc.it, tc.c) {
				t.Errorf("with the switch off it read a sacrifice")
			}
		})
	}
}

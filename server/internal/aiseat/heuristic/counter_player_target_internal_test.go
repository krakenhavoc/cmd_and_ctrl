package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8571: only a nonpermanent spell that declares its caster's draw and
// nothing else is a harmless player target; one that declares nothing
// may do anything. Burn and discard at the bot keep their
// CounterValue.
func TestHarmlessPlayerTarget(t *testing.T) {
	item := &protocol.StackItemView{Kind: "spell"}
	cases := []struct {
		name, typeLine string
		purpose        *protocol.PurposeView
		want           bool
	}{
		{"Gitaxian Probe", "Sorcery", &protocol.PurposeView{Draws: 1, Answers: &[]string{"value"}}, true},
		{"Mind Rake (undeclared)", "Sorcery", nil, false},
		{"Draw and discard", "Sorcery", &protocol.PurposeView{Draws: 1, Targets: &[]protocol.TargetPurposeView{{Slot: 0, Discards: 1}}}, false},
		{"Lightning Bolt", "Instant", &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}}, false},
		{"Mind Rot", "Sorcery", &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Discards: 2}}}, false},
		{"Abeyance", "Instant", &protocol.PurposeView{Draws: 1, Answers: &[]string{"restrict"}}, false},
		{"Leadership Vacuum", "Instant", &protocol.PurposeView{Draws: 1, Answers: &[]string{"remove"}}, false},
		{"Curse of the Pierced Heart", "Enchantment — Aura Curse", nil, false},
	}
	for _, tc := range cases {
		c := &protocol.CardView{Name: tc.name, TypeLine: tc.typeLine, Purpose: tc.purpose}
		if got := harmlessPlayerTarget(c, item); got != tc.want {
			t.Errorf("%s: harmlessPlayerTarget = %v, want %v", tc.name, got, tc.want)
		}
	}
}

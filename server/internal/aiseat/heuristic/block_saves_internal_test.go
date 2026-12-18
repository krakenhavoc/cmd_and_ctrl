package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6701 (Config.BlockKillSaves): only a save that costs no mana and no
// tap of a tapped or creature source undoes a block's kill for sure.
func TestFreeSaveRow(t *testing.T) {
	survive := &protocol.PurposeView{Answers: &[]string{"survive"}, Saves: &protocol.SavesView{Matches: "creatures"}}
	spirit := &protocol.CardView{Name: "Selfless Spirit", TypeLine: "Creature — Spirit", Tapped: true}
	altar := &protocol.CardView{Name: "Shield Altar", TypeLine: "Artifact"}
	for _, tc := range []struct {
		name string
		src  *protocol.CardView
		row  protocol.ActivatedAbilityView
		want bool
	}{
		{"sacrifice, tapped attacker", spirit, protocol.ActivatedAbilityView{SacrificeSelf: true, Purpose: survive}, true},
		{"mana cost", spirit, protocol.ActivatedAbilityView{SacrificeSelf: true, ManaCost: "{1}{W}", Purpose: survive}, false},
		{"tap of a creature", spirit, protocol.ActivatedAbilityView{TapCost: true, Purpose: survive}, false},
		{"tap of an untapped artifact", altar, protocol.ActivatedAbilityView{TapCost: true, Purpose: survive}, true},
		{"life cost", spirit, protocol.ActivatedAbilityView{SacrificeSelf: true, LifeCost: 2, Purpose: survive}, false},
		{"no saves class", spirit, protocol.ActivatedAbilityView{SacrificeSelf: true, Purpose: &protocol.PurposeView{Answers: &[]string{"survive"}}}, false},
		{"protect only", spirit, protocol.ActivatedAbilityView{SacrificeSelf: true, Purpose: &protocol.PurposeView{Answers: &[]string{"protect"}, Saves: &protocol.SavesView{Matches: "creatures"}}}, false},
	} {
		if got := freeSaveRow(tc.src, &tc.row); got != tc.want {
			t.Errorf("%s: freeSaveRow = %v, want %v", tc.name, got, tc.want)
		}
	}
}

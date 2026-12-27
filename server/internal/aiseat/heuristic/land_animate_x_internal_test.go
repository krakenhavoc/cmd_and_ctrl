package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// animatedLandX reads the two X/X sizes it knows, and no other (#6610).
func TestAnimatedLandXReadsItsTwoSizes(t *testing.T) {
	answers := []string{"animate"}
	me := "seat-0"
	cmdr := protocol.CardView{InstanceID: "c", Name: "Gonti", TypeLine: "Legendary Creature", ManaCost: "{2}{U}{B}{B}", IsCommander: true, Owner: me}
	st := &state{me: me, view: &protocol.GameView{Seats: []protocol.PlayerView{{ID: me, Command: protocol.ZoneView{Cards: []protocol.CardView{cmdr}}}}}}
	for _, tc := range []struct {
		label, cost string
		x, want     int
		reach       bool
	}{
		{"{3}: Until end of turn, this land becomes an X/X green Plant creature with reach, where X is the greatest mana value among your commanders. It's still a land.", "{3}", 0, 5, true},
		{"{X}{G}: Until end of turn, this land becomes an X/X green Hydra creature. It's still a land. X can't be 0.", "{X}{G}", 4, 4, false},
		// X at 0 makes a 0/0 that dies (CR 704.5f).
		{"{X}{G}: Until end of turn, this land becomes an X/X green Hydra creature. It's still a land. X can't be 0.", "{X}{G}", 0, 0, false},
		// Any other X is not read.
		{"{2}: Until end of turn, this land becomes an X/X Elemental creature, where X is the number of Allies you control. It's still a land.", "{2}", 0, 0, false},
	} {
		src := &protocol.CardView{InstanceID: "l", Name: "Land", TypeLine: "Land"}
		row := &protocol.ActivatedAbilityView{Label: tc.label, ManaCost: tc.cost, Purpose: &protocol.PurposeView{Answers: &answers}}
		got := st.animatedLandX(src, row, tc.x)
		if tc.want == 0 {
			if got != nil {
				t.Errorf("%q at X=%d: read a %d/%d", tc.label, tc.x, got.Power, got.Toughness)
			}
			continue
		}
		if got == nil || got.Power != tc.want || got.Toughness != tc.want || hasKeyword(got, "reach") != tc.reach {
			t.Errorf("%q at X=%d: got %+v, want a %d/%d", tc.label, tc.x, got, tc.want, tc.want)
		}
	}
}

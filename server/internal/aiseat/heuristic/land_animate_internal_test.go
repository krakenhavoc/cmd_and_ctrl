package heuristic

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// animatedLand reads the size and the creature's own keywords off the
// row's label, never a quoted ability it grants (#8351).
func TestAnimatedLandReadsTheLabel(t *testing.T) {
	answers := []string{"animate"}
	for _, tc := range []struct {
		label      string
		pow, tgh   int
		keywords   []string
		unreadable bool
	}{
		{"{3}{W}{U}: Until end of turn, this land becomes a 4/4 white and blue Elemental creature with flying and vigilance. It's still a land.", 4, 4, []string{"flying", "vigilance"}, false},
		{"{1}{W}{B}: Until end of turn, this land becomes a 2/3 white and black Elemental creature with lifelink. It's still a land.", 2, 3, []string{"lifelink"}, false},
		{"{1}{B}{R}: Until end of turn, this land becomes a 2/2 black and red Elemental creature with \"{X}: This creature gets +X/+0 until end of turn.\" It's still a land.", 2, 2, nil, false},
		// A counter in the label is animate_self_paid.go's stay (#7632),
		// so Raging Ravine is not read as a self-animation.
		{"{2}{R}{G}: Until end of turn, this land becomes a 3/3 red and green Elemental creature with \"Whenever this creature attacks, put a +1/+1 counter on it.\" It's still a land.", 0, 0, nil, true},
		{"{1}: This land becomes a 2/2 creature with all creature types until end of turn. It's still a land.", 2, 2, nil, false},
		{"{3}: Until end of turn, this land becomes an X/X green Plant creature with reach.", 0, 0, nil, true},
	} {
		src := &protocol.CardView{InstanceID: "l", Name: "Land", TypeLine: "Land"}
		row := &protocol.ActivatedAbilityView{Label: tc.label, ManaCost: "{1}", Purpose: &protocol.PurposeView{Answers: &answers}}
		got := animatedLand(src, row)
		if tc.unreadable {
			if got != nil {
				t.Errorf("%q: read a size from a label without one", tc.label)
			}
			continue
		}
		if got == nil || got.Power != tc.pow || got.Toughness != tc.tgh || !isCreature(got) {
			t.Fatalf("%q: got %+v, want a %d/%d creature", tc.label, got, tc.pow, tc.tgh)
		}
		for _, kw := range landAnimateKeywords {
			if hasKeyword(got, kw) != slices.Contains(tc.keywords, kw) {
				t.Errorf("%q: keyword %q is %v", tc.label, kw, hasKeyword(got, kw))
			}
		}
	}
}

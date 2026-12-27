package game

import (
	"testing"

	"github.com/google/uuid"
)

// WasCast separates the two kinds of copy: one put onto the stack was not
// cast (CR 707.10), one that was cast (CR 707.12, CR 722.3c) was.
func TestWasCastTellsACastCopyFromAStackCopy(t *testing.T) {
	you := uuid.New()
	for _, tc := range []struct {
		name string
		item *StackItem
		want bool
	}{
		{"a cast spell", &StackItem{Kind: StackItemSpell, Controller: you, CastFromZone: ZoneHand}, true},
		{"a cast copy", &StackItem{Kind: StackItemSpell, Controller: you, CastFromZone: ZoneExile, IsCopy: true}, true},
		{"a stack copy", &StackItem{Kind: StackItemSpell, Controller: you, IsCopy: true}, false},
		{"a triggered ability", &StackItem{Kind: StackItemTriggered, Controller: you}, false},
		{"nothing", nil, false},
	} {
		if got := tc.item.WasCast(); got != tc.want {
			t.Errorf("%s: WasCast = %v, want %v", tc.name, got, tc.want)
		}
		if tc.item == nil {
			continue
		}
		if got := (SplitSecondGrant{YouCast: true}).reaches(you, tc.item, Card{}); got != tc.want {
			t.Errorf("%s: a split second grant on spells you cast reaches it = %v, want %v", tc.name, got, tc.want)
		}
	}
}

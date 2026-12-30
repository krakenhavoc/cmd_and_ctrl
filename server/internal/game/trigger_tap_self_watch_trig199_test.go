package game

import (
	"testing"

	"github.com/google/uuid"
)

// trig199: City of Brass's row (TapSelfDamage) is set aside only when no
// step can tap its permanent: none writes it and none spends mana.
func TestTapSelfWatchSetAsideOnlyWhenNothingCanTapIt(t *testing.T) {
	city := uuid.New()
	row := TriggeredAbility{Watches: []EventKind{EventTapCard}, TapSelfDamage: 1}
	tapOther := map[EventKind]bool{EventTapCard: true}
	for _, c := range []struct {
		name    string
		row     TriggeredAbility
		emits   map[EventKind]bool
		written map[uuid.UUID]bool
		want    bool
	}{
		{"a tap of another permanent", row, tapOther, map[uuid.UUID]bool{uuid.New(): true}, true},
		{"a tap of City of Brass itself", row, tapOther, map[uuid.UUID]bool{city: true}, false},
		{"a mana payment", row, map[EventKind]bool{EventTapCard: true, EventManaSpent: true, EventManaAdded: true}, nil, false},
		{"a mana ability's activation", row, map[EventKind]bool{EventTapCard: true, EventManaAbilityActivated: true}, nil, false},
		{"a row that declares no tap damage", TriggeredAbility{Watches: []EventKind{EventTapCard}}, tapOther, nil, false},
	} {
		if got := tapSelfWatchSetAside(c.row, city, c.emits, batchEntries{written: c.written}); got != c.want {
			t.Errorf("%s: set aside %v, want %v", c.name, got, c.want)
		}
	}
}

package game

import "testing"

func TestCommandZoneOnlyRow(t *testing.T) {
	for _, c := range []struct {
		zones []ZoneKind
		want  bool
	}{
		{nil, false},
		{[]ZoneKind{ZoneCommand}, true},
		{[]ZoneKind{ZoneCommand, ZoneBattlefield}, false},
		{[]ZoneKind{ZoneGraveyard}, false},
	} {
		if got := commandZoneOnlyRow(&TriggeredAbility{Zones: c.zones}); got != c.want {
			t.Errorf("zones %v: %v, want %v", c.zones, got, c.want)
		}
	}
}

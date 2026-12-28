package game

import "testing"

// A token row is read past only when it watches attack declarations and
// nothing else (#8657): those can't happen while a batch resolves
// (CR 508.3a, 508.4). A row that also watches its own entry, or a state
// trigger, is not.
func TestTokenRowOnlyAttacks(t *testing.T) {
	for _, c := range []struct {
		name string
		row  TriggeredAbility
		want bool
	}{
		{"whenever this attacks", TriggeredAbility{Watches: []EventKind{EventAttack}}, true},
		{"enters or attacks", TriggeredAbility{Watches: []EventKind{EventETB, EventAttack}}, false},
		{"dies", TriggeredAbility{Watches: []EventKind{EventLTB}, Dies: true}, false},
		{"watches nothing", TriggeredAbility{}, false},
		{"a state trigger", TriggeredAbility{Watches: []EventKind{EventAttack}, State: "probe"}, false},
	} {
		if got := tokenRowOnlyAttacks(&c.row); got != c.want {
			t.Errorf("%s: tokenRowOnlyAttacks = %v, want %v", c.name, got, c.want)
		}
	}
}

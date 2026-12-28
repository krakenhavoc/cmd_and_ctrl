package game

import (
	"testing"

	"github.com/google/uuid"
)

// self_pinned_record_9098_test.go — #9098: a record that changes only one
// permanent for as long as it remains on the battlefield is no ripple.
func TestSelfPinnedWhileOnBattlefieldRecord(t *testing.T) {
	x, y := uuid.New(), uuid.New()
	d := Duration{Kind: ForAsLongAs, Condition: WhileSourceOnBattlefield, Source: x, SourceEnteredAt: 7}
	haste := []Mod{AddKeywordsMod("haste")}
	for _, c := range []struct {
		name string
		se   ScopedEffect
		want bool
	}{
		{"dash's haste", ScopedEffect{Affected: []AffectedObject{PinObject(x, 7)}, Mods: haste, Duration: d}, true},
		{"another permanent too", ScopedEffect{Affected: []AffectedObject{PinObject(x, 7), PinObject(y, 3)}, Mods: haste, Duration: d}, false},
		{"another permanent only", ScopedEffect{Affected: []AffectedObject{PinObject(y, 3)}, Mods: haste, Duration: d}, false},
		{"an older entry of it", ScopedEffect{Affected: []AffectedObject{PinObject(x, 6)}, Mods: haste, Duration: d}, false},
		{"a live set", ScopedEffect{Affected: []AffectedObject{PinObject(x, 7)}, Scope: ScopeOpponentsCreatures, Mods: haste, Duration: d}, false},
		{"while you control it", ScopedEffect{Affected: []AffectedObject{PinObject(x, 7)}, Mods: haste,
			Duration: Duration{Kind: ForAsLongAs, Condition: WhileYouControlSource, Source: x, SourceEnteredAt: 7, Player: y}}, false},
		{"a duration with more on it", ScopedEffect{Affected: []AffectedObject{PinObject(x, 7)}, Mods: haste,
			Duration: Duration{Kind: ForAsLongAs, Condition: WhileSourceOnBattlefield, Source: x, SourceEnteredAt: 7, Pinned: y}}, false},
		{"no affected set", ScopedEffect{Mods: haste, Duration: d}, false},
	} {
		if got := selfPinnedWhileOnBattlefieldRecord(&c.se); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

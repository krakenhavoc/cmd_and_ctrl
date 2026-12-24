package game

import "testing"

// replacement_entry_commute_test.go covers #7745: declared changes to an
// entry that commute ("enters tapped", extra counters) are one answer to
// the CR 616.1 prompt, and an effect that would drop out in some order
// still asks. The catalog half is
// cards/effects/tests/r/replacement_entry_commute_test.go.

func TestCommutingEntryModifications(t *testing.T) {
	tapped := ReplacementEffect{Modification: ModifyEntersTapped()}
	plusOne := ReplacementEffect{Modification: ModifyEntersWithCounters(CounterPlusOne, 1)}
	vigilance := ReplacementEffect{Modification: ModifyEntersWithCounters(CounterVigilance, 1)}
	untappedOnly := plusOne
	untappedOnly.AppliesTo = func(ev *ReplacementEvent, _ *Game, _ *Card) bool { return !ev.EntersTapped }
	bare := plusOne
	bare.AppliesTo = func(ev *ReplacementEvent, _ *Game, _ *Card) bool { return ev.EntersWithCounters[CounterPlusOne] == 0 }
	undeclared := ReplacementEffect{}
	mayTap := tapped
	mayTap.Optional = true
	ownTap := tapped
	ownTap.SelfReplacement = true
	exile := ReplacementEffect{Modification: ModifyExileInstead()}

	cases := []struct {
		name    string
		effects []ReplacementEffect
		want    bool
	}{
		{"tapped and a counter", []ReplacementEffect{tapped, plusOne}, true},
		{"two counters", []ReplacementEffect{plusOne, plusOne, vigilance}, true},
		{"tapped twice and a counter", []ReplacementEffect{tapped, tapped, plusOne}, true},
		{"a counter only while untapped", []ReplacementEffect{tapped, untappedOnly}, false},
		{"a counter only on a bare entry", []ReplacementEffect{plusOne, bare}, false},
		{"one undeclared", []ReplacementEffect{tapped, undeclared}, false},
		{"a may", []ReplacementEffect{mayTap, plusOne}, false},
		{"the card's own entry", []ReplacementEffect{ownTap, plusOne}, false},
		{"exile instead", []ReplacementEffect{exile, plusOne}, false},
	}
	g := newActiveGame(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := &ReplacementEvent{Kind: RepEventMove, NewZone: ZoneBattlefield, EntersWithCounters: map[string]int{"charge": 1}}
			applicable := make([]activeReplacement, 0, len(tc.effects))
			for i, e := range tc.effects {
				applicable = append(applicable, activeReplacement{id: ReplacementEffectID(i + 1), effect: e})
			}
			var got bool
			g.WithWriteLock(func() { got = g.commutingEntryModificationsLocked(ev, applicable) })
			if got != tc.want {
				t.Errorf("commuting = %v, want %v", got, tc.want)
			}
			if ev.EntersTapped || len(ev.EntersWithCounters) != 1 || ev.EntersWithCounters["charge"] != 1 {
				t.Errorf("the check changed the event: tapped %v, counters %v", ev.EntersTapped, ev.EntersWithCounters)
			}
		})
	}
	t.Run("not an entry", func(t *testing.T) {
		ev := &ReplacementEvent{Kind: RepEventDamage, DamageAmount: 2}
		applicable := []activeReplacement{{id: 1, effect: tapped}, {id: 2, effect: plusOne}}
		var got bool
		g.WithWriteLock(func() { got = g.commutingEntryModificationsLocked(ev, applicable) })
		if got {
			t.Error("a damage event was read as an entry")
		}
	})
}

package game

import (
	"testing"

	"github.com/google/uuid"
)

// #8121: AutoTapNeverPlans, which the view sends as auto_tap_skips, is the
// answer the pickers themselves give. Every shape here sits on a board that
// refuses nothing on its own account, so the two must be opposites.
func TestAutoTapNeverPlansIsThePickersAnswer(t *testing.T) {
	noop := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	tap := func(edit func(*ManaAbilityShape)) ManaAbilityShape {
		a := ManaAbilityShape{TapCost: true, Produced: "{W}"}
		edit(&a)
		return a
	}
	for _, tc := range []struct {
		name  string
		shape ManaAbilityShape
		never bool
	}{
		{"a plain tap", tap(func(*ManaAbilityShape) {}), false},
		{"a rider that declares its damage (a painland)", tap(func(a *ManaAbilityShape) { a.Rider, a.RiderSelfDamage = noop, 1 }), false},
		{"a rider that declares the counter it runs out of (Gemstone Mine)", tap(func(a *ManaAbilityShape) {
			a.Rider, a.RiderSacrificeWhenOutOf = noop, "mining"
			a.RemoveCounters = &CounterRemovalCost{Counter: "mining", N: 1}
		}), false},
		{"tap and exile this (Abyssal Lotus)", tap(func(a *ManaAbilityShape) { a.ExileSelf = true }), false},
		{"tap and sacrifice this (Lotus Petal)", tap(func(a *ManaAbilityShape) { a.SacrificeCost = true }), false},
		{"a life cost", tap(func(a *ManaAbilityShape) { a.LifeCost = 1 }), false},
		{"an opaque rider (Hourglass of the Lost)", tap(func(a *ManaAbilityShape) { a.Rider = noop }), true},
		{"a sacrifice of another permanent", tap(func(a *ManaAbilityShape) { a.SacrificeOther = &TargetSpec{Min: 1, Max: 1} }), true},
		{"an exert", tap(func(a *ManaAbilityShape) { a.ExertCost = true }), true},
		{"a chosen player (Spectral Searchlight)", tap(func(a *ManaAbilityShape) { a.ChosenPlayerAdds = true }), true},
		{"an unless any player pays offer (Rhystic Cave)", tap(func(a *ManaAbilityShape) { a.UnlessAnyPlayerPays = "{1}" }), true},
		{"any number of counters", tap(func(a *ManaAbilityShape) { a.RemoveCounters = &CounterRemovalCost{Counter: "mining", Variable: true} }), true},
		{"no generic costs (Jegantha)", tap(func(a *ManaAbilityShape) { a.Restrictions = []string{ManaRestrictNoGeneric} }), true},
		{"no cost at all", ManaAbilityShape{Produced: "{W}"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.shape.AutoTapNeverPlans(); got != tc.never {
				t.Errorf("AutoTapNeverPlans = %v, want %v", got, tc.never)
			}
			g := newActiveGame(t)
			me := g.Seats[0]
			src := manaSource(g, me, tc.shape)
			g.mu.Lock()
			defer g.mu.Unlock()
			findBattlefieldCard(g, src).Counters = map[string]int{"mining": 3}
			planned := false
			for _, s := range gatherSources(g, me.ID, nil, &autoTapWish{}, false) {
				planned = planned || s.CardID == src
			}
			if planned == tc.never {
				t.Errorf("the auto-tapper plans it: %v, and the flag says never: %v", planned, tc.never)
			}
		})
	}
}

// A card in hand is the exile picker's: the Spirit Guides' row is planned,
// and one with a rider is not.
func TestAutoTapNeverPlansReadsTheHandPicker(t *testing.T) {
	guide := ManaAbilityShape{ExileSelf: true, Produced: "{R}", Zones: []ZoneKind{ZoneHand}}
	if guide.AutoTapNeverPlans() {
		t.Error("a Spirit Guide's row is planned from the hand")
	}
	guide.Rider = func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	if !guide.AutoTapNeverPlans() {
		t.Error("a hand row with a rider is never planned")
	}
}

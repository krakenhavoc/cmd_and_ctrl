package game

import (
	"testing"

	"github.com/google/uuid"
)

// replacement_order_skips_test.go covers the engine half of #7931 (a
// permanent's own plain entry effect) and #7932 (one shield that prevents
// all of the damage). The real cards are in
// cards/effects/tests/r/replacement_own_entry_test.go and
// replacement_prevent_all_test.go.

const (
	skipOwnKey    = "00000000-0000-4000-8000-000000793101"
	skipOtherKey  = "00000000-0000-4000-8000-000000793102"
	skipThirdKey  = "00000000-0000-4000-8000-000000793103"
	skipShieldKey = "00000000-0000-4000-8000-000000793201"
)

func ownEntry(m ReplacementModification) ReplacementEffect {
	return ReplacementEffect{
		Watches: []EventKind{EventZoneMove},
		AppliesTo: func(ev *ReplacementEvent, _ *Game, src *Card) bool {
			return ev.Kind == RepEventMove && ev.NewZone == ZoneBattlefield && src != nil && ev.CardID == src.InstanceID
		},
		Replace:      func(ev *ReplacementEvent, _ *Game, _ *Card) error { m.Apply(ev); return nil },
		Modification: m,
		Label:        "own",
	}
}

func othersEntry(m ReplacementModification) ReplacementEffect {
	r := ownEntry(m)
	r.AppliesTo = func(ev *ReplacementEvent, _ *Game, src *Card) bool {
		return ev.Kind == RepEventMove && ev.NewZone == ZoneBattlefield && src != nil && ev.CardID != src.InstanceID
	}
	r.Label = "other"
	return r
}

func skipOrderPrompts(g *Game) (n int) {
	for _, c := range g.PendingChoices {
		if c.Kind == PendingChoiceReplacementOrder {
			n++
		}
	}
	return n
}

// enterUnder puts a permanent whose own entry effects are `own` onto the
// battlefield beside one permanent per entry of `others`.
func enterUnder(t *testing.T, own []ReplacementEffect, others ...ReplacementEffect) (g *Game, id uuid.UUID) {
	t.Helper()
	keys := []string{skipOtherKey, skipThirdKey}
	byKey := map[string][]ReplacementEffect{skipOwnKey: own}
	for i, r := range others {
		byKey[keys[i]] = []ReplacementEffect{r}
	}
	stubCatalogReplacements(t, byKey)
	g = newActiveGame(t)
	me := g.Seats[0]
	for i := range others {
		pushReplacementSource(g, keys[i], g.Seats[1].ID)
	}
	id = uuid.New()
	me.Hand.PushTop(Card{InstanceID: id, Name: "Entrant", TypeLine: "Artifact", OracleID: skipOwnKey, Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		if _, err := g.PutFromHandOntoBattlefieldForEffect(id, HandEntryOptions{Controller: me.ID}); err != nil {
			t.Fatal(err)
		}
	})
	return g, id
}

func TestAPermanentsOwnPlainEntryEffectIsNotAnOrderPrompt(t *testing.T) {
	tapped, two := ModifyEntersTapped(), ModifyEntersWithCounters(CounterPlusOne, 2)
	untap := othersEntry(tapped)
	untap.Modification = ReplacementModification{}
	untap.AppliesTo = func(ev *ReplacementEvent, _ *Game, src *Card) bool {
		return ev.Kind == RepEventMove && ev.NewZone == ZoneBattlefield && ev.EntersTapped && ev.CardID != src.InstanceID
	}
	untap.Replace = func(ev *ReplacementEvent, _ *Game, _ *Card) error { ev.EntersTapped = false; return nil }
	bareOnly := ownEntry(two)
	bareOnly.AppliesTo = func(ev *ReplacementEvent, _ *Game, src *Card) bool {
		return ev.Kind == RepEventMove && ev.NewZone == ZoneBattlefield && ev.CardID == src.InstanceID && !ev.EntersTapped
	}
	may := ownEntry(two)
	may.Optional = true
	undeclared := ownEntry(tapped)
	undeclared.Modification = ReplacementModification{}
	self := ownEntry(tapped)
	self.SelfReplacement = true

	cases := []struct {
		name     string
		own      []ReplacementEffect
		others   []ReplacementEffect
		asked    int
		counters int
	}{
		{"tapped beside tapped", []ReplacementEffect{ownEntry(tapped)}, []ReplacementEffect{othersEntry(tapped)}, 0, 0},
		{"counters beside tapped", []ReplacementEffect{ownEntry(two)}, []ReplacementEffect{othersEntry(tapped)}, 0, 2},
		{"both at once", []ReplacementEffect{ownEntry(ModifyEntersTappedWithCounters(CounterPlusOne, 2))},
			[]ReplacementEffect{othersEntry(tapped), othersEntry(two)}, 0, 4},
		{"two of its own", []ReplacementEffect{ownEntry(two), ownEntry(tapped)}, nil, 0, 2},
		{"undeclared", []ReplacementEffect{undeclared}, []ReplacementEffect{othersEntry(tapped)}, 1, 0},
		{"a may", []ReplacementEffect{may}, []ReplacementEffect{othersEntry(tapped)}, 1, 0},
		{"flagged a self-replacement", []ReplacementEffect{self}, []ReplacementEffect{othersEntry(tapped)}, 1, 0},
		{"its own drops out once tapped", []ReplacementEffect{bareOnly}, []ReplacementEffect{othersEntry(tapped)}, 1, 0},
		{"tapping switches an untapper on", []ReplacementEffect{ownEntry(tapped)}, []ReplacementEffect{othersEntry(tapped), untap}, 1, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, id := enterUnder(t, tc.own, tc.others...)
			if n := skipOrderPrompts(g); n != tc.asked {
				t.Fatalf("%d order prompts, want %d", n, tc.asked)
			}
			c := findBattlefieldCard(g, id)
			if tc.asked > 0 {
				if c != nil {
					t.Error("it entered behind the prompt")
				}
				// The first window asks: nothing was applied before it.
				for _, p := range g.PendingChoices {
					if ev := p.replacementResume; ev != nil && (ev.ev.EntersTapped || len(ev.ev.EntersWithCounters) != 0) {
						t.Error("an effect was applied before the order was asked")
					}
				}
				return
			}
			if c == nil || !c.Tapped || countersOnCard(g, id, CounterPlusOne) != tc.counters {
				t.Errorf("entered as %+v, want tapped with %d counters", c, tc.counters)
			}
		})
	}
}

func damageChange(m ReplacementModification) ReplacementEffect {
	return ReplacementEffect{
		Watches: []EventKind{EventDealDamage},
		AppliesTo: func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
			return ev.Kind == RepEventDamage && ev.DamageAmount > 0
		},
		Replace:      func(ev *ReplacementEvent, _ *Game, _ *Card) error { m.Apply(ev); return nil },
		Modification: m,
		Label:        "change",
	}
}

func preventAll() ReplacementEffect {
	r := damageChange(ReplacementModification{})
	r.Replace = func(ev *ReplacementEvent, _ *Game, _ *Card) error { ev.Cancel(); return nil }
	r.Prevention, r.PreventsAll, r.Label = true, true, "shield"
	return r
}

func TestOnePreventAllShieldIsAppliedFirst(t *testing.T) {
	double, half := damageChange(ModifyMultiply(2)), damageChange(ModifyHalve())
	partial := damageChange(ModifyHalve())
	partial.Prevention = true
	redirect := damageChange(ModifyRedirect())
	redirect.RedirectsDamage = true
	undeclared := damageChange(ReplacementModification{})
	may := damageChange(ModifyMultiply(2))
	may.Optional = true
	readsAmount := preventAll()
	readsAmount.PreventsAll = false
	small := preventAll()
	small.AppliesTo = func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
		return ev.Kind == RepEventDamage && ev.DamageAmount > 0 && ev.DamageAmount <= 3
	}
	// #10376: a shield with an additional effect (Nine Lives) beside a
	// partial prevention still asks, and so does a partial prevention
	// with an additional effect, a budget or a redirection of its own.
	rider := preventAll()
	rider.Then = BodyRef{key: "probe/then"}
	partialRider := damageChange(ModifyHalve())
	partialRider.Prevention, partialRider.Then = true, BodyRef{key: "probe/then"}
	partialBudget := damageChange(ModifyHalve())
	partialBudget.Prevention, partialBudget.BudgetPerTurn = true, 1
	preventOne := damageChange(ModifyPrevent(1))
	preventOne.Prevention = true
	atFour := damageChange(ReplacementModification{})
	atFour.AppliesTo = func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
		return ev.Kind == RepEventDamage && ev.DamageAmount >= 4
	}

	cases := []struct {
		name    string
		amount  int
		effects []ReplacementEffect
		asked   int
	}{
		{"a doubler", 3, []ReplacementEffect{double, preventAll()}, 0},
		{"a doubler and an adder", 3, []ReplacementEffect{double, preventAll(), damageChange(ModifyAdd(2))}, 0},
		{"a halving that leaves some", 2, []ReplacementEffect{half, preventAll()}, 0},
		{"a halving that leaves none", 1, []ReplacementEffect{half, preventAll()}, 1},
		{"a partial prevention", 4, []ReplacementEffect{partial, preventAll()}, 0},
		{"a partial prevention that leaves none", 1, []ReplacementEffect{partial, preventAll()}, 0},
		{"a doubler and a partial prevention", 4, []ReplacementEffect{double, partial, preventAll()}, 0},
		{"a doubler and a partial prevention that leaves none", 1, []ReplacementEffect{double, partial, preventAll()}, 0},
		{"two partial preventions", 3, []ReplacementEffect{partial, preventOne, preventAll()}, 0},
		{"a partial prevention beside a shield with a rider", 4, []ReplacementEffect{partial, rider}, 1},
		{"a partial prevention with a rider", 4, []ReplacementEffect{partialRider, preventAll()}, 1},
		{"a partial prevention with a budget", 4, []ReplacementEffect{partialBudget, preventAll()}, 1},
		{"a partial prevention and a redirection", 4, []ReplacementEffect{partial, redirect, preventAll()}, 1},
		{"a partial prevention and no shield", 4, []ReplacementEffect{partial, double}, 1},
		{"two shields", 3, []ReplacementEffect{preventAll(), preventAll()}, 1},
		{"two shields and a doubler", 3, []ReplacementEffect{preventAll(), double, preventAll()}, 1},
		{"a redirection", 3, []ReplacementEffect{redirect, preventAll()}, 1},
		{"an undeclared change", 3, []ReplacementEffect{undeclared, preventAll()}, 1},
		{"a may", 3, []ReplacementEffect{may, preventAll()}, 1},
		{"an undeclared shield", 3, []ReplacementEffect{double, readsAmount}, 1},
		{"doubled out of the shield's reach", 2, []ReplacementEffect{double, small}, 1},
		{"doubling switches another effect on", 2, []ReplacementEffect{double, preventAll(), atFour}, 1},
		{"no shield", 3, []ReplacementEffect{double, damageChange(ModifyAdd(2))}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			byKey := map[string][]ReplacementEffect{}
			keys := []string{skipShieldKey, skipOtherKey, skipThirdKey}
			for i, r := range tc.effects {
				byKey[keys[i]] = []ReplacementEffect{r}
			}
			stubCatalogReplacements(t, byKey)
			g := newActiveGame(t)
			for i := range tc.effects {
				pushReplacementSource(g, keys[i], g.Seats[0].ID)
			}
			before := g.Seats[0].Life
			g.WithWriteLock(func() {
				if err := g.DealDamageToPlayerForEffect(g.Battlefield.Cards[0].InstanceID, g.Seats[0].ID, tc.amount); err != nil {
					t.Fatal(err)
				}
			})
			if n := skipOrderPrompts(g); n != tc.asked || g.Seats[0].Life != before {
				t.Errorf("%d order prompts and %d damage, want %d and none", n, before-g.Seats[0].Life, tc.asked)
			}
		})
	}
}

func TestScopedShieldPreventsAll(t *testing.T) {
	for name, tc := range map[string]struct {
		mod  Mod
		want bool
	}{
		"Fog":                 {Mod{Kind: ModPreventCombatDamage}, true},
		"Take the Bait":       {Mod{Kind: ModPreventFromSource, CombatOnly: true}, true},
		"Inkshield's rider":   {Mod{Kind: ModPreventCombatDamage, Then: "x"}, false},
		"a charge":            {Mod{Kind: ModPreventFromSource, Amount: 3}, false},
		"a random amount":     {Mod{Kind: ModPreventFromSource, EachRandomUpTo: 2}, false},
		"the next 3 damage":   {Mod{Kind: ModPreventDamage, Amount: 3}, false},
		"the next time":       {Mod{Kind: ModPreventNextFromSource}, false},
		"a doubled damage":    {Mod{Kind: ModMultiplyDamage, Amount: 2}, false},
		"a scoped redirected": {Mod{Kind: ModRedirectDamage}, false},
	} {
		if got := scopedShieldPreventsAll(tc.mod); got != tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

package game

import (
	"testing"

	"github.com/google/uuid"
)

// replacement_order_skips_test.go covers the engine half of #7931 (a
// permanent's own plain entry effect). The real cards are in
// cards/effects/tests/r/replacement_own_entry_test.go.

const (
	skipOwnKey   = "00000000-0000-4000-8000-000000793101"
	skipOtherKey = "00000000-0000-4000-8000-000000793102"
	skipThirdKey = "00000000-0000-4000-8000-000000793103"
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

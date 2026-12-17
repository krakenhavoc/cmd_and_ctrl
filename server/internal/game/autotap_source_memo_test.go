package game

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// #6736: a gather read through ManaSourceMemo is the gather made
// without it, for every exclusion form the planner reads: absent, TRUE
// (excluded outright) and FALSE (sacrifice-named, ADR 0135 §4), on a
// battlefield source that taps, one that sacrifices itself and a hand
// source that exiles itself.
func TestManaSourceMemoGatherMatchesTheGather(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	put := func(c Card) uuid.UUID {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = p.ID, p.ID
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	forest := put(Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	put(Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	treasure := put(Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure", ManaAbilities: []ManaAbilityShape{{
		TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color",
	}}})
	gold := put(Card{Name: "Gold", TypeLine: "Token Artifact — Gold", ManaAbilities: []ManaAbilityShape{{
		SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "Sacrifice: Add one mana of any color",
	}}})
	guide := Card{InstanceID: uuid.New(), Owner: p.ID, Controller: p.ID, Name: "Red Guide", TypeLine: "Creature — Spirit Ape",
		ManaAbilities: []ManaAbilityShape{{ExileSelf: true, Produced: "{R}", Zones: []ZoneKind{ZoneHand}, Label: "Exile this card from your hand: Add {R}"}}}
	p.Hand.Cards = []Card{guide}

	sets := map[string]map[uuid.UUID]bool{
		"none":                    nil,
		"forest outright":         {forest: true},
		"forest named":            {forest: false},
		"treasure outright":       {treasure: true},
		"treasure named":          {treasure: false},
		"gold named, guide named": {gold: false, guide.InstanceID: false},
		"guide outright":          {guide.InstanceID: true},
		"everything":              {forest: true, treasure: false, gold: true, guide.InstanceID: true},
	}
	g.WithWriteLock(func() {
		memo := NewManaSourceMemo(g)
		for name, excluded := range sets {
			for _, costed := range []bool{false, true} {
				for _, noTriggers := range []bool{false, true} {
					plain := &autoTapWish{g: g, controller: p.ID, noTriggerMana: noTriggers}
					via := &autoTapWish{g: g, controller: p.ID, noTriggerMana: noTriggers, sources: memo}
					want := gatherSources(g, p.ID, excluded, plain, costed)
					got := gatherSources(g, p.ID, excluded, via, costed)
					if len(want) == 0 && len(got) == 0 {
						continue
					}
					if !reflect.DeepEqual(got, want) {
						t.Errorf("%s (costed %v, no trigger mana %v): through the memo %d sources %+v, want %d %+v",
							name, costed, noTriggers, len(got), got, len(want), want)
					}
				}
			}
		}
		if memo.Gathers > 4 || memo.Hits == 0 {
			t.Errorf("memo made %d gathers and answered %d, want at most 4 gathers (one per key) and the rest answered", memo.Gathers, memo.Hits)
		}
		// The FALSE entry is the one the filter has to read twice: the
		// Treasure's ability sacrifices it, so sacrifice-named drops it,
		// while a sacrifice-named Forest keeps tapping.
		via := &autoTapWish{g: g, controller: p.ID, sources: memo}
		for _, s := range gatherSources(g, p.ID, map[uuid.UUID]bool{treasure: false, forest: false}, via, false) {
			if s.CardID == treasure {
				t.Errorf("a sacrifice-named Treasure is still a source: its only mana ability sacrifices it")
			}
		}
	})
}

// A wish that is not neutral never reads the memo: a cast's spend
// context, or a source kind the payer wishes for.
func TestManaSourceMemoSkipsAWishedGather(t *testing.T) {
	g := newActiveGame(t)
	memo := NewManaSourceMemo(g)
	for name, w := range map[string]*autoTapWish{
		"cast":        {g: g, spend: ManaSpendContext{Purpose: SpendPurposeCast}, sources: memo},
		"kinds":       {g: g, kinds: ManaSourceTreasure, sources: memo},
		"source only": {g: g, spend: ManaSpendContext{SourceOnly: ManaSourceKinds(1)}, sources: memo},
		"other game":  {g: g, sources: NewManaSourceMemo(newActiveGame(t))},
	} {
		if w.memoFor(g) != nil {
			t.Errorf("%s: memoFor answered from the memo", name)
		}
	}
	if (&autoTapWish{g: g, sources: memo}).memoFor(g) == nil {
		t.Errorf("a neutral wish did not read the memo")
	}
}

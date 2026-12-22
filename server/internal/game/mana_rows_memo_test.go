package game

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

// mana_rows_memo_test.go pins #7234: the no-origins read of a merged
// mana list answers from a memo keyed on its parts' identity, and the
// answer is the list the merge builds, element for element.

// stubManaCatalog swaps CatalogManaAbilities for a fixed table of
// shared slices, as the real catalog hands out a definition's rows.
func stubManaCatalog(t *testing.T, table map[string][]ManaAbilityShape) {
	t.Helper()
	prev := CatalogManaAbilities
	CatalogManaAbilities = func(key string) []ManaAbilityShape { return table[key] }
	resetMergedManaRows()
	t.Cleanup(func() { CatalogManaAbilities = prev; resetMergedManaRows() })
}

func manaRowsMemoTable() map[string][]ManaAbilityShape {
	tap := func(produced, label string) ManaAbilityShape {
		return ManaAbilityShape{TapCost: true, Produced: produced, Label: label}
	}
	return map[string][]ManaAbilityShape{
		"dual-rg":   {tap("{R|G}", "Add {R} or {G}")},
		"dual-wu":   {tap("{W|U}", "Add {W} or {U}")},
		"tri-bant":  {tap("{G|W|U}", "Add {G}, {W}, or {U}")},
		"sol-ring":  {tap("{C}{C}", "Add {C}{C}")},
		"two-rows":  {tap("{B}", "Add {B}"), {Produced: "{C}", Label: "Add {C}", LifeCost: 1}},
		"lantern":   {tap("{W|U|B|R|G}", "Add one mana of any color")},
		"cryptolth": {tap("{W|U|B|R|G}", "Add one mana of any color")},
		"elf":       {tap("{G}", "Add {G}")},
		"empty":     nil,
	}
}

// TestMergedManaRowsMatchTheMerge compares, on random lands and mana
// creatures with random land types and grants, the memoised no-origins
// rows with the origins read (which is never memoised) and with a
// second ask, also with the memo clearing itself at a tiny bound.
func TestMergedManaRowsMatchTheMerge(t *testing.T) {
	stubManaCatalog(t, manaRowsMemoTable())
	owns := []string{"", "dual-rg", "dual-wu", "tri-bant", "sol-ring", "two-rows", "elf", "empty"}
	grantKeys := []string{"", "lantern", "cryptolth", "elf", "empty", "dual-rg"}
	subs := []string{"Plains", "Island", "Swamp", "Mountain", "Forest", "Gate", "forest"}
	for _, limit := range []int{mergedManaRowsLimit, 5} {
		t.Run("", func(t *testing.T) {
			old := mergedManaRowsLimit
			mergedManaRowsLimit = limit
			t.Cleanup(func() { mergedManaRowsLimit = old; resetMergedManaRows() })
			resetMergedManaRows()
			rng := rand.New(rand.NewPCG(7234, uint64(limit)))
			for i := 0; i < 20000; i++ {
				c := Card{OracleID: owns[rng.IntN(len(owns))]}
				ch := &Characteristic{Types: []string{"Creature"}}
				if rng.IntN(4) != 0 {
					ch.Types = []string{"Land"}
					for n := rng.IntN(4); n > 0; n-- {
						ch.Subtypes = append(ch.Subtypes, subs[rng.IntN(len(subs))])
					}
				}
				for n := rng.IntN(7); n > 0; n-- {
					ch.GrantedAbilities = append(ch.GrantedAbilities, GrantedAbility{Key: grantKeys[rng.IntN(len(grantKeys))]})
				}
				c.effective = ch
				want, _ := ManaAbilitiesWithOriginsOf(&c)
				for rep := 0; rep < 2; rep++ {
					got := manaAbilitiesOf(&c)
					if !reflect.DeepEqual(got, want) && (len(got) != 0 || len(want) != 0) {
						t.Fatalf("card %d (own %q, %+v) ask %d: rows %+v, want %+v", i, c.OracleID, ch, rep, got, want)
					}
				}
			}
		})
	}
}

// TestMergedManaRowsRepeatIsSharedAndClipped: a Forest under Chromatic
// Lantern asked again gets the same read-only list, allocation free,
// and an append by a reader cannot write into it.
func TestMergedManaRowsRepeatIsSharedAndClipped(t *testing.T) {
	withoutCacheChecks(t)
	stubManaCatalog(t, manaRowsMemoTable())
	c := basicLandCard("Forest")
	c.effective = &Characteristic{Types: []string{"Land"}, Subtypes: []string{"Forest"},
		GrantedAbilities: []GrantedAbility{{Key: "lantern"}}}
	first := manaAbilitiesOf(&c)
	if len(first) != 2 || first[0].Produced != "{G}" || first[1].Produced != "{W|U|B|R|G}" {
		t.Fatalf("rows = %+v, want {G} then any colour", first)
	}
	again := manaAbilitiesOf(&c)
	if &again[0] != &first[0] {
		t.Errorf("a repeat built a new list")
	}
	if cap(again) != len(again) {
		t.Errorf("cap %d, len %d; want the capacity clipped", cap(again), len(again))
	}
	grown := append(again, ManaAbilityShape{Produced: "{C}"})
	grown[0].Produced = "{X}"
	if got := manaAbilitiesOf(&c); len(got) != 2 || got[0].Produced != "{G}" {
		t.Errorf("after an append the kept rows read %+v", got)
	}
	if n := testing.AllocsPerRun(100, func() { _ = manaAbilitiesOf(&c) }); n != 0 {
		t.Errorf("a repeat allocated %.1f times, want 0", n)
	}
}

// TestMultiTypeLandRowsAreSharedByOrder: a two-type land's rows are the
// same slice on every ask and follow the subtype order.
func TestMultiTypeLandRowsAreSharedByOrder(t *testing.T) {
	withoutCacheChecks(t)
	a := Card{Name: "Savannah", TypeLine: "Land — Forest Plains"}
	a.stampPrinted()
	b := Card{Name: "Sandsteppe Citadel", TypeLine: "Land — Plains Forest"}
	b.stampPrinted()
	ra, rb := intrinsicLandManaAbilities(&a), intrinsicLandManaAbilities(&b)
	if len(ra) != 2 || ra[0].Produced != "{G}" || ra[1].Produced != "{W}" {
		t.Fatalf("Forest Plains rows = %+v", ra)
	}
	if len(rb) != 2 || rb[0].Produced != "{W}" || rb[1].Produced != "{G}" {
		t.Fatalf("Plains Forest rows = %+v", rb)
	}
	if again := intrinsicLandManaAbilities(&a); &again[0] != &ra[0] {
		t.Errorf("a repeat built new rows")
	}
	if got := testing.AllocsPerRun(50, func() { _ = intrinsicLandManaAbilities(&a) }); got != 0 {
		t.Errorf("a two-type land's rows allocated %.0f times; want 0", got)
	}
}

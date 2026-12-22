package game

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

// mana_rows_memo_test.go pins #7234's two shared answers: a land with
// several basic land types reads its intrinsic rows from
// intrinsicLandOrderRows, and the planner's no-origins read of a
// permanent with granted mana rows answers from mergedManaMemo. Both
// must hand back exactly the rows the old builds made.

const (
	mrDual    = "mana-rows-memo-dual"    // "{T}: Add {B} or {G}."
	mrCity    = "mana-rows-memo-city"    // "{T}: Add one mana of any color."
	mrSignet  = "mana-rows-memo-signet"  // "{1}, {T}: Add {W}{U}."
	mrLantern = "mana-rows-memo-lantern" // granted "{T}: Add one mana of any color."
	mrExtra   = "mana-rows-memo-extra"   // granted "{T}: Add {C}{C}."
	mrNone    = "mana-rows-memo-none"    // a grant with no mana rows
)

func stubManaRowsMemoCatalog(t *testing.T) {
	t.Helper()
	defs := map[string]*CardDef{
		mrDual:              {ManaAbilities: []ManaAbilityShape{{TapCost: true, Produced: "{B|G}", Label: "Add {B} or {G}"}}},
		mrCity:              {ManaAbilities: []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}},
		mrSignet:            {ManaAbilities: []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{U}", Label: "{1}, {T}: Add {W}{U}"}}},
		GrantKey(mrLantern): {ManaAbilities: []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}},
		GrantKey(mrExtra):   {ManaAbilities: []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}"}}},
		GrantKey(mrNone):    {},
	}
	prev := CatalogLookup
	CatalogLookup = func(key string) *CardDef { return defs[key] }
	t.Cleanup(func() { CatalogLookup = prev })
}

// oldIntrinsicRows is intrinsicLandManaAbilities' multi-type build
// before #7234: one fresh row per distinct basic land type, in the
// order the subtypes name them.
func oldIntrinsicRows(subtypes []string) []ManaAbilityShape {
	var out []ManaAbilityShape
	var seen uint8
	for _, sub := range subtypes {
		for i, lt := range landTypeMana {
			if !equalFoldASCII(sub, lt.Subtype) || seen&(1<<i) != 0 {
				continue
			}
			seen |= 1 << i
			out = append(out, ManaAbilityShape{TapCost: true, Produced: lt.Produced, Label: lt.Label})
		}
	}
	return out
}

// TestManaRowsMemoMatchesTheBuild pins both on random permanents: an own
// catalog row or none, zero to five basic land types in any order (some
// repeated, plus a non-basic subtype), and zero to five grants. The
// no-origins read, asked twice (a miss, then the memo), lists the same
// rows as the origins read, which never takes the memo, and a
// multi-type land's intrinsic rows match the old build.
func TestManaRowsMemoMatchesTheBuild(t *testing.T) {
	stubManaRowsMemoCatalog(t)
	rng := rand.New(rand.NewPCG(7234, 4))
	owns := []string{"", mrDual, mrCity, mrSignet}
	subs := []string{"Plains", "Island", "Swamp", "Mountain", "Forest", "Gate", "swamp"}
	grantKeys := []string{GrantKey(mrLantern), GrantKey(mrExtra), GrantKey(mrNone)}
	hits := 0
	for i := 0; i < 2000; i++ {
		c := Card{Name: "Memo Fixture", OracleID: owns[rng.IntN(len(owns))], TypeLine: "Land"}
		ch := &Characteristic{Types: []string{"Land"}}
		for n := rng.IntN(6); n > 0; n-- {
			ch.Subtypes = append(ch.Subtypes, subs[rng.IntN(len(subs))])
		}
		for n := rng.IntN(6); n > 0; n-- {
			ch.GrantedAbilities = append(ch.GrantedAbilities, GrantedAbility{Key: grantKeys[rng.IntN(len(grantKeys))]})
		}
		c.effective = ch

		if got, want := intrinsicLandManaAbilities(&c), oldIntrinsicRows(ch.Subtypes); !reflect.DeepEqual(got, want) && (len(got) != 0 || len(want) != 0) {
			t.Fatalf("permanent %d (%v): intrinsic rows %+v, the old build %+v", i, ch.Subtypes, got, want)
		}
		want, _ := untaxedManaAbilityRows(&c, true)
		_, memo := mergedManaKeyOf(&c, nil, nil, ch.GrantedAbilities)
		var rows [2][]ManaAbilityShape
		for pass := range rows {
			got, _ := untaxedManaAbilityRows(&c, false)
			if !reflect.DeepEqual(got, want) && (len(got) != 0 || len(want) != 0) {
				t.Fatalf("permanent %d pass %d (own %q, %v, %d grants): rows %+v, want %+v", i, pass, c.OracleID, ch.Subtypes, len(ch.GrantedAbilities), got, want)
			}
			rows[pass] = got
		}
		if memo {
			hits++
			if cap(rows[1]) != len(rows[1]) {
				t.Fatalf("permanent %d: shared rows have spare capacity %d > %d", i, cap(rows[1]), len(rows[1]))
			}
			if &rows[0][0] != &rows[1][0] {
				t.Fatalf("permanent %d: the second read rebuilt its rows", i)
			}
		}
	}
	if hits == 0 {
		t.Fatal("no permanent took the memo")
	}
}

// TestManaRowsMemoMissesASwappedCatalog: the key is the identity of the
// slices the merge reads, so a catalog that answers with other rows is a
// miss, never the old answer.
func TestManaRowsMemoMissesASwappedCatalog(t *testing.T) {
	stubManaRowsMemoCatalog(t)
	c := Card{Name: "Forest", OracleID: mrDual, TypeLine: "Land — Swamp Forest"}
	c.effective = &Characteristic{Types: []string{"Land"}, Subtypes: []string{"Swamp", "Forest"},
		GrantedAbilities: []GrantedAbility{{Key: GrantKey(mrLantern)}}}
	first, _ := untaxedManaAbilityRows(&c, false)
	if len(first) != 2 || first[1].Produced != "{W|U|B|R|G}" {
		t.Fatalf("rows = %+v, want the dual's row and the granted row", first)
	}
	prev := CatalogLookup
	CatalogLookup = func(key string) *CardDef {
		if key == GrantKey(mrLantern) {
			return &CardDef{ManaAbilities: []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}}
		}
		return prev(key)
	}
	t.Cleanup(func() { CatalogLookup = prev })
	got, _ := untaxedManaAbilityRows(&c, false)
	if len(got) != 2 || got[1].Produced != "{C}" {
		t.Fatalf("after the swap rows = %+v, want the new granted row", got)
	}
}

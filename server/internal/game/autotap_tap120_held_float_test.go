package game

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// autotap_tap120_held_float_test.go — #9947. The held-cards judge reads
// what a plan leaves floating with floatAfter, which copies the pool's
// spend order. tap102 gave the pool two orders floatAfter did not copy:
// a floating {C} held back for a held {C} card (#9822, spendWish.keepC),
// and mana the step's end empties spent before mana the payer's statics
// keep (#9877 / #9930, ManaSpendContext.poolKeeps). These tests fail on
// develop 333636bd1.

// floatSources is one tap source per entry, each making one mana with
// the given options, and the plan that taps them all.
func floatSources(opts ...[]string) (tapPlan, []tapSource) {
	var plan tapPlan
	var sources []tapSource
	for _, o := range opts {
		id := uuid.New()
		sources = append(sources, tapSource{CardID: id, Slots: []ProducedManaEntry{{Options: o}}})
		plan = append(plan, plannedTap{CardID: id})
	}
	return plan, sources
}

// keepsRed is Leyline Tyrant's forecast: red mana stays past the step.
func keepsRed() *stepEndKeep {
	return &stepEndKeep{rules: manaPoolRules{keepColors: map[string]bool{"R": true}}}
}

func wantFloat(t *testing.T, got [][]string, want ...string) {
	t.Helper()
	var flat []string
	for _, o := range got {
		if len(o) != 1 {
			t.Fatalf("float %v: want one option per mana", got)
		}
		flat = append(flat, o[0])
	}
	if !reflect.DeepEqual(flat, want) {
		t.Errorf("float = %v, want %v", flat, want)
	}
}

// Case 1: a plan making {C} and {W} pays {1}. The pool leaves the {C} for
// a held {C} card (keepC), so the judge reads the {C} as floating.
func TestFloatAfterHoldsBackAFloatingColorlessForAHeldColorlessPip(t *testing.T) {
	plan, sources := floatSources([]string{"C"}, []string{"W"})
	wantFloat(t, floatAfter(plan, sources, costFor(t, "{1}"), [5]int{}, 1, nil), "C")
	// Guard: with no held {C} the {C} is spent first, as before (tap76).
	wantFloat(t, floatAfter(plan, sources, costFor(t, "{1}"), [5]int{}, 0, nil), "W")
}

// A kept {C} goes after a kept colour, as spendGenericKeeping spends the
// held runs: {C}, {W} and {U} paying {1} with {W} and {C} both held
// leaves both, and spends the {U}; paying {2}, the {W} goes before the
// {C}.
func TestFloatAfterSpendsAKeptColorBeforeAKeptColorless(t *testing.T) {
	plan, sources := floatSources([]string{"C"}, []string{"W"}, []string{"U"})
	keepW := [5]int{1, 0, 0, 0, 0}
	wantFloat(t, floatAfter(plan, sources, costFor(t, "{1}"), keepW, 1, nil), "C", "W")
	wantFloat(t, floatAfter(plan, sources, costFor(t, "{2}"), keepW, 1, nil), "C")
}

// Case 2: Leyline Tyrant keeps red. A plan making {R} and {G} pays an
// {R/G} pip: the pool's hybridLasting pays it with the {G} the step's
// end takes, and the {R} stays, so the judge reads the {R} as floating.
func TestFloatAfterPaysAHybridPipWithManaThatEmpties(t *testing.T) {
	plan, sources := floatSources([]string{"R"}, []string{"G"})
	wantFloat(t, floatAfter(plan, sources, costFor(t, "{R/G}"), [5]int{}, 0, keepsRed()), "R")
	// Guard: with no forecast the first mana met pays it, as before.
	wantFloat(t, floatAfter(plan, sources, costFor(t, "{R/G}"), [5]int{}, 0, nil), "G")
	// Guard: a held card's colour still beats lasting (hybridLasting
	// never lowers keepCoverage): with a {G} card held the {R} pays.
	wantFloat(t, floatAfter(plan, sources, costFor(t, "{R/G}"), [5]int{0, 0, 0, 0, 1}, 0, keepsRed()), "G")
}

// And the generic part (spendGenericLasting): {R} and {G} paying {1}
// under Leyline Tyrant spend the {G}; with no forecast, the {R} first in
// W U B R G order, as before.
func TestFloatAfterPaysGenericWithManaThatEmpties(t *testing.T) {
	plan, sources := floatSources([]string{"R"}, []string{"G"})
	wantFloat(t, floatAfter(plan, sources, costFor(t, "{1}"), [5]int{}, 0, keepsRed()), "R")
	wantFloat(t, floatAfter(plan, sources, costFor(t, "{1}"), [5]int{}, 0, nil), "G")
}

// The judge: Wastes and a Plains paying {1} in the main phase, with
// Eldritch Immunity {C} held and no other source of {C}. The pool leaves
// the Wastes' {C} floating, so the judge counts the held card as castable
// from it (floatPayable). On develop it read the {W} as left, and the
// card as not castable.
func TestHeldJudgeCountsAHeldColorlessCardFromAFloatingColorless(t *testing.T) {
	g, p := heldTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == "zz-wastes" {
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
		}
		return nil
	})
	wastes := pushBattlefieldForTest(g, p.ID, "Wastes", "Basic Land", "zz-wastes")
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
	pushHandSpell(p, "Eldritch Immunity", "Instant", "{C}")

	paid := costFor(t, "{1}")
	wish := &autoTapWish{g: g, controller: p.ID, spend: ManaSpendContext{wish: &spendWish{}}}
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: heldCardsFor(g, p.ID, uuid.Nil), sources: NewManaSourceMemo(g), paid: &paid}
	if len(j.held) != 1 || !j.held[0].now {
		t.Fatalf("held = %+v, want Eldritch Immunity castable this step", j.held)
	}
	sources := gatherSources(g, p.ID, nil, nil, false)
	plan := tapPlan{{CardID: wastes}, {CardID: plains}}
	sc, _ := j.judge(plan, sources)
	if sc.payable != 0 {
		t.Fatalf("payable = %d, want 0: no untapped source of {C} is left", sc.payable)
	}
	if sc.floatPayable != 1 {
		t.Errorf("floatPayable = %d (float %v), want 1: the Wastes' {C} floats for Eldritch Immunity", sc.floatPayable, j.float)
	}
}

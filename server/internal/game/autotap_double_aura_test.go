package game

import "testing"

// #7031: a Forest under two trigger-mana Auras makes three. A two-mana
// spell beside two plain Forests is paid in full by the plain ones; the
// enchanted Forest tapped alone floats its third mana.
func TestAutoTapLeavesATripleForestForTwoPlainOnes(t *testing.T) {
	g, me, _ := triggerTable(t)
	grown := pushForest(g, me)
	pushAuraOn(g, me, "Wild Growth", plannerWildGrowthOracle, grown)
	pushAuraOn(g, me, "Utopia Sprawl", plannerWildGrowthOracle, grown)
	a := pushForest(g, me)
	b := pushForest(g, me)

	if !payAutoTapped(t, g, me, "{1}{G}", 0) {
		t.Fatal("{1}{G} was not paid")
	}
	if isTapped(t, g, grown) || !isTapped(t, g, a) || !isTapped(t, g, b) {
		t.Errorf("tapped: enchanted %v, plain %v %v; want the two plain Forests", isTapped(t, g, grown), isTapped(t, g, a), isTapped(t, g, b))
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

// The guard: the enchanted Forest is the only green source, so it pays.
func TestAutoTapTapsATripleForestWhenItIsTheOnlyGreen(t *testing.T) {
	g, me, _ := triggerTable(t)
	grown := pushForest(g, me)
	pushAuraOn(g, me, "Wild Growth", plannerWildGrowthOracle, grown)
	pushAuraOn(g, me, "Utopia Sprawl", plannerWildGrowthOracle, grown)
	pushLandFor(g, me, "Island", "Basic Land — Island")

	if !payAutoTapped(t, g, me, "{1}{G}", 0) {
		t.Fatal("{1}{G} was not paid")
	}
	if !isTapped(t, g, grown) {
		t.Error("the enchanted Forest, the only green source, was not tapped")
	}
}

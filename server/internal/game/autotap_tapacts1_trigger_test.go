package game

import "testing"

// autotap_tapacts1_trigger_test.go — tapacts1's boards: a mana trigger
// that doubles a whole kind of land (Nissa, Who Shakes the World's
// Forests; here the planner tests' Crypt Ghast stub, whose Swamps make
// {B}{B}) made the auto-tapper overshoot on an activated ability's cost,
// and leaving one doubled land out had the planner take another.

// tapacts1Table is triggerTable with Crypt Ghast out and an empty hand.
func tapacts1Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, me, _ := triggerTable(t)
	me.Hand.Cards = nil
	pushPlannerSource(g, me, "Crypt Ghast", "Creature — Spirit", plannerGhastOracle)
	return g, me
}

// Chitterspitter's {G} (seed 135404, turn 20): with Nissa out, every
// Forest and Canopy Vista (a Forest Plains) makes two. A doubled land
// tapped for a lone {G} floats one; leaving one out had the planner take
// the next. Hinterland Harbor, which no trigger reaches, pays exactly.
func TestAutoTapPaysOneManaWithALandTheTriggerDoesNotDouble(t *testing.T) {
	g, me := tapacts1Table(t)
	s1 := pushLandFor(g, me, "Swamp", "Basic Land — Swamp")
	s2 := pushLandFor(g, me, "Swamp", "Basic Land — Swamp")
	sea := pushLandFor(g, me, "Underground Sea", "Land — Island Swamp")
	dual := pushPlannerSource(g, me, "Drowned Catacomb", "Land", "", tapAbility("{U|B}"))

	if !payAutoTapped(t, g, me, "{B}", 0) {
		t.Fatal("{B} was not paid")
	}
	if !isTapped(t, g, dual) || isTapped(t, g, s1) || isTapped(t, g, s2) || isTapped(t, g, sea) {
		t.Errorf("tapped: Catacomb %v, Swamps %v %v, Sea %v; want the Catacomb alone",
			isTapped(t, g, dual), isTapped(t, g, s1), isTapped(t, g, s2), isTapped(t, g, sea))
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

// Arch of Orazca's {5} (seed 135413, turn 10): three doubled Forests make
// six, floating one and leaving Incubation Druid's three, short of held
// Ruinous Intrusion {3}{G}. One Forest and the Druid pay exactly and
// leave two Forests, which pay for it.
func TestAutoTapLeavesDoubledLandsForAHeldCardWhenAManaCreaturePaysExactly(t *testing.T) {
	g, me := tapacts1Table(t)
	for range 3 {
		pushLandFor(g, me, "Swamp", "Basic Land — Swamp")
	}
	druid := pushIntrinsicPermanent(g, me, "Incubation Druid", "Creature — Elf Druid", []ManaAbilityShape{tapAbility("{B}{B}{B}")}, nil)
	pushHandSpell(me, "Ruinous Intrusion", "Instant", "{3}{B}")

	if !payAutoTapped(t, g, me, "{5}", 0) {
		t.Fatal("{5} was not paid")
	}
	if !isTapped(t, g, druid) {
		t.Error("Incubation Druid was not tapped")
	}
	if n := tappedCount(g, me.ID); n != 2 {
		t.Errorf("%d permanents tapped, want 2: one Swamp and the Druid", n)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

// The guard: with nothing held, the doubled lands pay and the mana
// creature stays untapped, though one mana floats. A plan that taps a
// mana creature only to float less is not taken (ADR 0136: Keep before
// mana left).
func TestAutoTapKeepsAManaCreatureUntappedWhenNothingHeldIsAtStake(t *testing.T) {
	g, me := tapacts1Table(t)
	for range 3 {
		pushLandFor(g, me, "Swamp", "Basic Land — Swamp")
	}
	druid := pushIntrinsicPermanent(g, me, "Incubation Druid", "Creature — Elf Druid", []ManaAbilityShape{tapAbility("{B}{B}{B}")}, nil)

	if !payAutoTapped(t, g, me, "{5}", 0) {
		t.Fatal("{5} was not paid")
	}
	if isTapped(t, g, druid) {
		t.Error("Incubation Druid was tapped with nothing held at stake")
	}
}

// The guard: a cost of two takes one doubled Swamp and floats nothing.
func TestAutoTapPaysTwoWithOneDoubledLand(t *testing.T) {
	g, me := tapacts1Table(t)
	pushLandFor(g, me, "Swamp", "Basic Land — Swamp")
	pushLandFor(g, me, "Swamp", "Basic Land — Swamp")
	pushPlannerSource(g, me, "Drowned Catacomb", "Land", "", tapAbility("{U|B}"))

	if !payAutoTapped(t, g, me, "{1}{B}", 0) {
		t.Fatal("{1}{B} was not paid")
	}
	if n := tappedCount(g, me.ID); n != 1 {
		t.Errorf("%d permanents tapped, want 1", n)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

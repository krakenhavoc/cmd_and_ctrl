package game

import "testing"

// autotap_tap18_test.go — tap18 (#7358). #3604's overshoot fit swaps a
// generic pick that makes more than the deficit for one that fits, among
// candidates sameGenericGroup calls interchangeable. Restricted mana this
// cast may spend ranks first in the generic order (#3874, ADR 0040 §4),
// but sameGenericGroup did not compare it, so Mishra's Workshop's
// artifact-only {C}{C}{C} was swapped for Sol Ring for a {2} artifact,
// leaving the Workshop that pays only for artifacts and tapping the rock
// that pays for anything (Prismatic Lens, seed 88209 r15).

// workshopShape is Mishra's Workshop: {T}: Add {C}{C}{C}, only to cast
// artifact spells.
func workshopShape() []ManaAbilityShape {
	return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}", Label: "Add {C}{C}{C}",
		Restrictions: []string{ManaRestrictAnyOf([]string{ManaRestrictCast, ManaRestrictType("Artifact")})}}}
}

// solRingShape is Sol Ring: {T}: Add {C}{C}.
func solRingShape() []ManaAbilityShape {
	return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}"}}
}

func TestAutoTapSpendsMishrasWorkshopNotSolRingForAnArtifact(t *testing.T) {
	g, me := restrictedBoard(t)
	ws := pushIntrinsicPermanent(g, me, "Mishra's Workshop", "Land", workshopShape(), nil)
	sol := pushIntrinsicPermanent(g, me, "Sol Ring", "Artifact", solRingShape(), nil)
	pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	pushBattlefieldForTest(g, me.ID, "Forest", "Basic Land — Forest", "")
	pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "")
	pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "")
	// Anzrag stays payable either way: the held-cards climb has nothing
	// to say, and the recruit's pick stands.
	pushHandSpell(me, "Anzrag, the Quake-Mole", "Legendary Creature — Mole God", "{2}{R}{G}")

	autoCast(t, g, me, "Prismatic Lens", "Artifact", "{2}", "")
	if !tappedOnBattlefield(t, g, ws) {
		t.Error("Mishra's Workshop stayed untapped; its artifact-only mana should pay the artifact")
	}
	if tappedOnBattlefield(t, g, sol) {
		t.Error("Sol Ring was tapped; its mana pays for any spell and should stay")
	}
}

// Guard: a spell the Workshop's mana cannot pay for taps Sol Ring and
// leaves the Workshop.
func TestAutoTapLeavesMishrasWorkshopForANonArtifact(t *testing.T) {
	g, me := restrictedBoard(t)
	ws := pushIntrinsicPermanent(g, me, "Mishra's Workshop", "Land", workshopShape(), nil)
	sol := pushIntrinsicPermanent(g, me, "Sol Ring", "Artifact", solRingShape(), nil)

	autoCast(t, g, me, "Divination", "Sorcery", "{2}", "")
	if tappedOnBattlefield(t, g, ws) {
		t.Error("Mishra's Workshop was tapped for a sorcery")
	}
	if !tappedOnBattlefield(t, g, sol) {
		t.Error("Sol Ring stayed untapped; it is the one source that pays")
	}
}

// Guard (#3604): between two plain sources the fit still stands. Sol Ring
// for a lone {1} floats a {C} nobody asked for; the Island pays exactly.
func TestAutoTapStillPaysALoneGenericWithAnIslandBesideSolRing(t *testing.T) {
	g, me := restrictedBoard(t)
	sol := pushIntrinsicPermanent(g, me, "Sol Ring", "Artifact", solRingShape(), nil)
	island := pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "")

	autoCast(t, g, me, "Ornithopter Kit", "Artifact", "{1}", "")
	if tappedOnBattlefield(t, g, sol) || !tappedOnBattlefield(t, g, island) {
		t.Errorf("Sol Ring tapped %v, Island tapped %v; want the Island alone", tappedOnBattlefield(t, g, sol), tappedOnBattlefield(t, g, island))
	}
}

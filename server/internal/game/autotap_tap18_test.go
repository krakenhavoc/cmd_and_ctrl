package game

import (
	"testing"

	"github.com/google/uuid"
)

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

// scorchedRuinsShape is Scorched Ruins: {T}: Add {C}{C}{C}{C}.
func scorchedRuinsShape() []ManaAbilityShape {
	return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}{C}", Label: "Add {C}{C}{C}{C}"}}
}

// anyColourRockShape is Model of Unity's {T}: Add one mana of any color.
func anyColourRockShape() []ManaAbilityShape {
	return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}
}

// sacLandShape is Crystal Vein ({C}) or Dwarven Ruins ({R}): "{T}: Add
// <c>" and "{T}, Sacrifice this: Add <c><c>".
func sacLandShape(c string) []ManaAbilityShape {
	return []ManaAbilityShape{
		{TapCost: true, Produced: c, Label: "Add " + c},
		{TapCost: true, SacrificeCost: true, Produced: c + c, Label: "Sacrifice: Add " + c + c},
	}
}

// coalStokerBoard is the #7361 board (seed 88705 r12, The Balrog of
// Moria's seat): Crystal Vein, Model of Unity, Scorched Ruins, Dwarven
// Ruins and a Mountain, with Final Act {4}{B}{B} and The Balrog of
// Moria {4}{B}{B}{R} held.
func coalStokerBoard(t *testing.T) (*Game, *Player, map[string]uuid.UUID) {
	t.Helper()
	g, me := restrictedBoard(t)
	ids := map[string]uuid.UUID{
		"Crystal Vein":   pushIntrinsicPermanent(g, me, "Crystal Vein", "Land", sacLandShape("{C}"), nil),
		"Model of Unity": pushIntrinsicPermanent(g, me, "Model of Unity", "Artifact", anyColourRockShape(), nil),
		"Scorched Ruins": pushIntrinsicPermanent(g, me, "Scorched Ruins", "Land", scorchedRuinsShape(), nil),
		"Dwarven Ruins":  pushIntrinsicPermanent(g, me, "Dwarven Ruins", "Land", sacLandShape("{R}"), nil),
		"Mountain":       pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", ""),
	}
	pushHandSpell(me, "Final Act", "Sorcery", "{4}{B}{B}")
	pushHandSpell(me, "The Balrog of Moria", "Legendary Creature — Avatar Demon", "{4}{B}{B}{R}")
	return g, me, ids
}

// #7361: Coal Stoker {3}{R} was paid with the Mountain, Scorched Ruins
// and Model of Unity, floating two. The Mountain pays the {R}; for the
// {3}, #3604's fit swapped Scorched Ruins (4 > 3) for Model of Unity
// (1), and the two left were paid with Scorched Ruins anyway, so Model
// of Unity's mana was never needed.
func TestAutoTapLeavesARockOutThatABigLandRecruitedAfterItCovers(t *testing.T) {
	g, me, ids := coalStokerBoard(t)
	autoCast(t, g, me, "Coal Stoker", "Creature — Elemental", "{3}{R}", "")
	tapped := 0
	for _, id := range ids {
		if tappedOnBattlefield(t, g, id) {
			tapped++
		}
	}
	if tappedOnBattlefield(t, g, ids["Scorched Ruins"]) && tappedOnBattlefield(t, g, ids["Model of Unity"]) && me.ManaPool.Total() >= 2 {
		t.Errorf("Model of Unity was tapped beside Scorched Ruins, which covers the generic without it; %d floating", me.ManaPool.Total())
	}
	if n := me.ManaPool.Total(); n > 1 {
		t.Errorf("%d mana floating (%d permanents tapped), want at most Scorched Ruins' 1 spare", n, tapped)
	}
}

// Guard: where the small source is needed beside the big one it stays.
// {5}{R}: the Mountain, Scorched Ruins and Model of Unity pay exactly.
func TestAutoTapKeepsARockTheBigLandDoesNotCover(t *testing.T) {
	g, me := restrictedBoard(t)
	pushIntrinsicPermanent(g, me, "Scorched Ruins", "Land", scorchedRuinsShape(), nil)
	model := pushIntrinsicPermanent(g, me, "Model of Unity", "Artifact", anyColourRockShape(), nil)
	pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")

	autoCast(t, g, me, "Big Spell", "Sorcery", "{5}{R}", "")
	if !tappedOnBattlefield(t, g, model) {
		t.Error("Model of Unity stayed untapped; the cost needs it")
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none", n)
	}
}

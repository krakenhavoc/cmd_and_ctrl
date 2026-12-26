package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_keep_test.go — #6690. The auto-tapper pays with a plain source
// before a land or rock with a non-mana activated ability (Strip Mine,
// Mind Stone), and with either before a creature's own mana ability
// (Llanowar Elves), which could otherwise attack or block. Ordering only:
// what is payable is unchanged.

const (
	testKeepElf       = "test-6690-elf"
	testKeepStripMine = "test-6690-strip-mine"
	testKeepMindStone = "test-6690-mind-stone"
	testKeepWolfRun   = "test-6690-wolf-run"
)

func keepManaHook(oracleID string) []ManaAbilityShape {
	switch oracleID {
	case testKeepElf:
		return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
	case testKeepStripMine, testKeepMindStone:
		return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
	case testKeepWolfRun:
		return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
	}
	return nil
}

// withKeepCatalog wires the mana rows above and a non-mana activated
// ability for each utility source.
func withKeepCatalog(t *testing.T) {
	t.Helper()
	withCatalogHook(t, keepManaHook)
	utility := ActivatedAbilityShape{
		Label:  "{T}, Sacrifice this: Destroy target land.",
		Cost:   AbilityCost{Tap: true},
		Effect: func(*Game, *StackItem) error { return nil },
	}
	stubActivatedFor(t, testKeepStripMine, utility)
	stubActivatedFor(t, testKeepMindStone, utility)
	stubActivatedFor(t, testKeepWolfRun, utility)
}

// keepPlanIs asserts the plan is exactly `want`.
func keepPlanIs(t *testing.T, plan []uuid.UUID, ok bool, want ...uuid.UUID) {
	t.Helper()
	if !ok || len(plan) != len(want) {
		t.Fatalf("plan = %v ok=%v, want %v", plan, ok, want)
	}
	got := planSet(plan)
	for _, id := range want {
		if !got[id] {
			t.Fatalf("plan = %v, want %v", plan, want)
		}
	}
}

// The creature goes on the battlefield first in each test, so board
// order alone would pick it.

func TestAutoTapPaysGenericWithALandBeforeAManaCreature(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")

	plan, ok := g.AutoTapForCost(p.ID, costFor(t, "{1}"), 0)
	keepPlanIs(t, plan, ok, forest)
}

func TestAutoTapPaysAColorWithALandBeforeAManaCreature(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")

	plan, ok := g.AutoTapForCost(p.ID, costFor(t, "{G}"), 0)
	keepPlanIs(t, plan, ok, forest)
}

// Colourless used to come first in the generic recruit, so the Strip
// Mine paid and the Mountain stayed untapped.
func TestAutoTapPaysGenericWithABasicBeforeAUtilityLand(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")

	plan, ok := g.AutoTapForCost(p.ID, costFor(t, "{1}"), 0)
	keepPlanIs(t, plan, ok, mountain)
}

func TestAutoTapPaysGenericWithABasicBeforeAUtilityRock(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Mind Stone", "Artifact", testKeepMindStone)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")

	plan, ok := g.AutoTapForCost(p.ID, costFor(t, "{1}"), 0)
	keepPlanIs(t, plan, ok, forest)
}

func TestAutoTapPaysAColorWithABasicBeforeAUtilityLand(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Kessig Wolf Run", "Land", testKeepWolfRun)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")

	plan, ok := g.AutoTapForCost(p.ID, costFor(t, "{R}"), 0)
	keepPlanIs(t, plan, ok, mountain)
}

// Between the two, the utility source pays: tapped, it loses one use
// this turn, where the creature could also have blocked.
func TestAutoTapPaysWithAUtilityLandBeforeAManaCreature(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)

	plan, ok := g.AutoTapForCost(p.ID, costFor(t, "{1}"), 0)
	keepPlanIs(t, plan, ok, strip)
}

// The colours the rest of the hand needs still come first: with a blue
// spell in hand, the Elves pay the {1} and the Island stays open. (A
// one-mana spell: since #6777 the hold is only for a card the one source
// left could pay.)
func TestAutoTapKeepsAColorTheHandNeedsOverAManaCreature(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	pushHandSpell(p, "Spell Pierce", "Instant", "{U}")
	elf := pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")

	plan, ok := g.AutoTapForCost(p.ID, costFor(t, "{1}"), 0)
	keepPlanIs(t, plan, ok, elf)
}

// Ordering only: when the creature and the utility land are all there
// is, they pay.
func TestAutoTapStillPaysWithACreatureAndAUtilityLand(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	elf := pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")

	plan, ok := g.AutoTapForCost(p.ID, costFor(t, "{G}{2}"), 0)
	if !ok || len(plan) != 3 {
		t.Fatalf("plan = %v ok=%v, want all three sources", plan, ok)
	}
	got := planSet(plan)
	if !got[elf] || !got[strip] {
		t.Errorf("plan = %v, want the Elves and the Strip Mine in it", plan)
	}
}

// A Treasure is still the last resort, behind the mana creature.
func TestAutoTapStillCracksATreasureAfterAManaCreature(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	pushIntrinsicPermanent(g, p, "Treasure", "Token Artifact — Treasure", []ManaAbilityShape{
		{TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"},
	}, nil)
	elf := pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)

	plan, ok := g.AutoTapForCost(p.ID, costFor(t, "{1}"), 0)
	keepPlanIs(t, plan, ok, elf)
}

// The rank itself.
func TestAutoTapKeepRank(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	elf := pushBattlefieldForTest(g, p.ID, "Llanowar Elves", "Creature — Elf Druid", testKeepElf)
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	want := map[uuid.UUID]int8{elf: keepManaCreature, strip: keepUtility, forest: keepPlain}
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if got := autoTapKeepRank(g, &c); got != want[c.InstanceID] {
				t.Errorf("%s: keep rank %d, want %d", c.Name, got, want[c.InstanceID])
			}
		}
	})
}

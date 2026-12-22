package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap12_test.go — tap12's boards (tapaudit9's #7162 and #7163).

const (
	testTap12Izzet    = "test-7163-izzet-signet"
	testTap12Talisman = "test-7163-talisman-of-creativity"
	testTap12Tower    = "test-7163-reliquary-tower"
)

func tap12Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap12Izzet:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{R}", Label: "{1}, {T}: Add {U}{R}"}}
		case testTap12Talisman:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{U|R}", Label: "Add {U} or {R}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTap12Tower:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
		}
		return nil
	})
	return g, p
}

// Dig Through Time after delve, {3}{U}{U} (#7163, seed 39318 t8): an
// Island, Izzet Signet, three Mountains, Reliquary Tower and Talisman of
// Creativity, with Lightning Bolt {R} and Swan Song {U} held. The costed
// retry tapped the Talisman for {C} beside one funding Mountain, leaving
// two Mountains, which pay only the Bolt. A second Mountain in the
// Talisman's place pays the same and leaves the Talisman, which pays
// either held card.
func TestAutoTapLeavesATalismanForAHeldCardWhereAMountainPays(t *testing.T) {
	g, p := tap12Table(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	izzet := pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTap12Izzet)
	var mountains []uuid.UUID
	for range 3 {
		mountains = append(mountains, pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testKeepCostedMountain))
	}
	tower := pushBattlefieldForTest(g, p.ID, "Reliquary Tower", "Land", testTap12Tower)
	talisman := pushBattlefieldForTest(g, p.ID, "Talisman of Creativity", "Artifact", testTap12Talisman)
	pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
	pushHandSpell(p, "Swan Song", "Instant", "{U}")
	life := p.Life

	if err := castAutoTapped(g, p, "{3}{U}{U}"); err != nil {
		t.Fatalf("auto-tapped {3}{U}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Island": island, "Izzet Signet": izzet, "Reliquary Tower": tower},
		map[string]uuid.UUID{"Talisman of Creativity": talisman})
	n := 0
	for _, m := range mountains {
		if tappedForTest(g, m) {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d Mountains tapped, want 2", n)
	}
	if p.Life != life {
		t.Errorf("life %d, want %d", p.Life, life)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: with nothing held, no life is paid and nothing floats.
func TestAutoTapTalismanBesideMountainsNothingHeld(t *testing.T) {
	g, p := tap12Table(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testKeepCostedIsland)
	pushBattlefieldForTest(g, p.ID, "Izzet Signet", "Artifact", testTap12Izzet)
	for range 3 {
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testKeepCostedMountain)
	}
	pushBattlefieldForTest(g, p.ID, "Reliquary Tower", "Land", testTap12Tower)
	pushBattlefieldForTest(g, p.ID, "Talisman of Creativity", "Artifact", testTap12Talisman)
	life := p.Life

	if err := castAutoTapped(g, p, "{3}{U}{U}"); err != nil {
		t.Fatalf("auto-tapped {3}{U}{U}: %v", err)
	}
	if p.Life != life {
		t.Errorf("life %d, want %d", p.Life, life)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
	if n := tappedCount(g, p.ID); n != 5 {
		t.Errorf("%d permanents tapped, want 5", n)
	}
}

// talismanAbilities is a Talisman: {T}: Add {C}; {T}: Add either colour,
// 1 damage to you.
func talismanAbilities(colors string) []ManaAbilityShape {
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	return []ManaAbilityShape{
		tapAbility("{C}"),
		{TapCost: true, Produced: colors, Label: "Add " + colors + ". 1 damage to you", Rider: rider, RiderSelfDamage: 1},
	}
}

// monumentTable is triggerTable with Forsaken Monument out (each {C}
// tapped for adds another {C}), Urza's Mine, two Talismans, a Forest and
// a Mountain, and an empty hand.
func monumentTable(t *testing.T, monument bool) (g *Game, me *Player, mine, hierarchy, dominance, forest, mountain uuid.UUID) {
	t.Helper()
	g, me, _ = triggerTable(t)
	me.Hand.Cards = nil
	if monument {
		pushPlannerSource(g, me, "Forsaken Monument", "Legendary Artifact", plannerMonumentOracle)
	}
	mine = pushPlannerSource(g, me, "Urza's Mine", "Land — Urza's Mine", "", tapAbility("{C}"))
	hierarchy = pushPlannerSource(g, me, "Talisman of Hierarchy", "Artifact", "", talismanAbilities("{W|B}")...)
	dominance = pushPlannerSource(g, me, "Talisman of Dominance", "Artifact", "", talismanAbilities("{U|B}")...)
	forest = pushLandFor(g, me, "Forest", "Basic Land — Forest")
	mountain = pushLandFor(g, me, "Mountain", "Basic Land — Mountain")
	return
}

// monumentHand is the hand at seed 39308 t8: four held cards, a Swamp
// for the land drop, and Ulalek, Fused Atrocity in the command zone.
func monumentHand(me *Player) {
	ulalek := NewCard("Ulalek, Fused Atrocity", me.ID)
	ulalek.TypeLine = "Legendary Creature — Eldrazi"
	ulalek.ManaCost = "{C/W}{C/U}{C/B}{C/R}{C/G}"
	me.Command.PushTop(ulalek)
	pushHandSpell(me, "Stone Idol Generator", "Artifact", "{5}")
	pushHandSpell(me, "Vile Redeemer", "Creature", "{2}{G}")
	pushHandSpell(me, "Black Market Connections", "Enchantment", "{2}{B}")
	pushHandSpell(me, "Toxic Deluge", "Sorcery", "{2}{B}")
	pushTypedCardToHandWithCost(me, "Swamp", "Basic Land — Swamp", "")
}

// Hedron Archive {4} beside Forsaken Monument (#7162, seed 39308 t8):
// Urza's Mine and a Talisman tapped for {C} make four, exactly. The
// first plan took the Mine, the Mountain and a Talisman (five); the held
// cards' climb swapped the Talisman for the Forest, leaving held Vile
// Redeemer {2}{G} no green, and leaving one basic out took the other.
func TestAutoTapPaysWithTwoDoubledColorlessSourcesBesideForsakenMonument(t *testing.T) {
	g, me, mine, hierarchy, dominance, forest, mountain := monumentTable(t, true)
	monumentHand(me)
	life := me.Life

	if err := castAutoTapped(g, me, "{4}"); err != nil {
		t.Fatalf("auto-tapped {4}: %v", err)
	}
	if isTapped(t, g, forest) || !isTapped(t, g, mine) {
		t.Errorf("tapped: Forest %v, Mountain %v, Mine %v, Talismans %v %v; want the Mine and one Talisman",
			isTapped(t, g, forest), isTapped(t, g, mountain), isTapped(t, g, mine), isTapped(t, g, hierarchy), isTapped(t, g, dominance))
	}
	if n := tappedCount(g, me.ID); n != 2 {
		t.Errorf("%d permanents tapped, want 2", n)
	}
	if me.Life != life {
		t.Errorf("life %d, want %d", me.Life, life)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

// The guard: without the Monument, the lands pay {4} as before (a
// Talisman's {C} is one mana), with no life paid and nothing floating.
func TestAutoTapPaysFourWithoutForsakenMonument(t *testing.T) {
	g, me, _, _, _, _, _ := monumentTable(t, false)
	monumentHand(me)
	life := me.Life

	if err := castAutoTapped(g, me, "{4}"); err != nil {
		t.Fatalf("auto-tapped {4}: %v", err)
	}
	if n := tappedCount(g, me.ID); n != 4 {
		t.Errorf("%d permanents tapped, want 4", n)
	}
	if me.Life != life {
		t.Errorf("life %d, want %d", me.Life, life)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

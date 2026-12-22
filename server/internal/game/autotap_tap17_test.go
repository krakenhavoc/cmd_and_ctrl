package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap17_test.go — tap17 (#7325): restricted mana is not mana
// left for any spell.

// fyndhornShape is Fyndhorn Elder: {T}: Add {G}{G}.
func fyndhornShape() []ManaAbilityShape {
	return []ManaAbilityShape{{TapCost: true, Produced: "{G}{G}", Label: "Add {G}{G}"}}
}

// zigguratBoard is the #7325 board (seed 87002 r4, Kimahri's seat):
// Ancient Ziggurat, a Forest, two Islands and Fyndhorn Elder, with
// Spellshift {3}{U}, Gemhide Sliver {1}{G} and Kimahri {2}{G}{U} held.
func zigguratBoard(t *testing.T) (*Game, *Player, map[string]uuid.UUID) {
	t.Helper()
	g, me := restrictedBoard(t)
	ids := map[string]uuid.UUID{
		"Ancient Ziggurat": pushIntrinsicPermanent(g, me, "Ancient Ziggurat", "Land", zigguratShape(), nil),
		"Forest":           pushBattlefieldForTest(g, me.ID, "Forest", "Basic Land — Forest", ""),
		"Island":           pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", ""),
		"Island 2":         pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", ""),
		"Fyndhorn Elder":   pushIntrinsicPermanent(g, me, "Fyndhorn Elder", "Creature — Elf Druid", fyndhornShape(), nil),
	}
	pushHandSpell(me, "Spellshift", "Instant", "{3}{U}")
	pushHandSpell(me, "Gemhide Sliver", "Creature — Sliver", "{1}{G}")
	pushHandSpell(me, "Kimahri, Valiant Guardian", "Legendary Creature — Human Warrior", "{2}{G}{U}")
	return g, me, ids
}

// The issue: Wistfulness {3}{G/U}{G/U}, a creature spell, was paid with
// the Forest, the Elder and both Islands, leaving the Ziggurat, whose
// mana only a creature spell can spend. The Ziggurat pays and the Forest,
// whose mana pays for anything, stays untapped.
func TestAutoTapSpendsAncientZigguratBeforeAForestForACreature(t *testing.T) {
	g, me, ids := zigguratBoard(t)
	autoCast(t, g, me, "Wistfulness", "Creature — Elemental Incarnation", "{3}{G/U}{G/U}", "")
	if !tappedOnBattlefield(t, g, ids["Ancient Ziggurat"]) {
		t.Error("Ancient Ziggurat stayed untapped; its creature-only mana should pay the creature spell")
	}
	if tappedOnBattlefield(t, g, ids["Forest"]) {
		t.Error("the Forest was tapped; it should stay untapped for any spell")
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", me.ManaPool)
	}
}

// The guard: an instant can't spend the Ziggurat's mana, so it pays from
// the other sources and the Ziggurat stays untapped.
func TestAutoTapLeavesAncientZigguratForAnInstant(t *testing.T) {
	g, me, ids := zigguratBoard(t)
	autoCast(t, g, me, "Instant", "Instant", "{3}{G/U}{G/U}", "")
	if tappedOnBattlefield(t, g, ids["Ancient Ziggurat"]) {
		t.Error("Ancient Ziggurat was tapped for an instant")
	}
}

// ramosShape is a Ramos artifact (Skull of Ramos for {B}, Heart of Ramos
// for {R}): "{T}: Add <c>" and "Sacrifice this: Add <c>", the second
// with no {T}.
func ramosShape(color string) []ManaAbilityShape {
	return []ManaAbilityShape{
		{TapCost: true, Produced: color, Label: "Add " + color},
		{SacrificeCost: true, Produced: color, Label: "Sacrifice: Add " + color},
	}
}

// #7326, seed 86104 r7 (Xira Arien's seat): Reiterate {1}{R}{R} was paid
// with a Forest and both Mountains beside an untapped Skull of Ramos.
// Skull of Ramos's {T} pays the {1}: the Forest stays untapped, and the
// Skull's sacrifice row is still there for a later payment.
func TestAutoTapTapsARamosArtifactBeforeALandItCouldSpare(t *testing.T) {
	g, me := restrictedBoard(t)
	forest := pushBattlefieldForTest(g, me.ID, "Forest", "Basic Land — Forest", "")
	m1 := pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	m2 := pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	skull := pushIntrinsicPermanent(g, me, "Skull of Ramos", "Artifact", ramosShape("{B}"), nil)
	pushHandSpell(me, "Xira's Held Card", "Creature — Insect", "{1}{B}{G}")
	autoCast(t, g, me, "Reiterate", "Instant", "{1}{R}{R}", "")
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Mountain": m1, "Mountain 2": m2, "Skull of Ramos": skull},
		map[string]uuid.UUID{"Forest": forest})
	if !onBattlefieldForTest(g, skull) {
		t.Error("Skull of Ramos was sacrificed; its {T} pays")
	}
}

// #7326, seed 86603 r10 (Nicol Bolas's seat): Change of Plans with X=1,
// {2}{U}, paid with an Island, a Mountain and a Swamp beside an untapped
// Heart of Ramos. The Heart's {T} pays one, and a land stays untapped.
func TestAutoTapTapsHeartOfRamosForAGenericBesideThreeLands(t *testing.T) {
	g, me := restrictedBoard(t)
	island := pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "")
	mountain := pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	swamp := pushBattlefieldForTest(g, me.ID, "Swamp", "Basic Land — Swamp", "")
	heart := pushIntrinsicPermanent(g, me, "Heart of Ramos", "Artifact", ramosShape("{R}"), nil)
	autoCast(t, g, me, "Change of Plans", "Instant", "{2}{U}", "")
	if !tappedOnBattlefield(t, g, heart) {
		t.Error("Heart of Ramos stayed untapped; its {T} pays the generic before a land")
	}
	if !tappedOnBattlefield(t, g, island) {
		t.Error("the Island was not tapped for {U}")
	}
	if tappedOnBattlefield(t, g, mountain) && tappedOnBattlefield(t, g, swamp) {
		t.Error("both the Mountain and the Swamp were tapped; one should stay untapped")
	}
	if !onBattlefieldForTest(g, heart) {
		t.Error("Heart of Ramos was sacrificed; its {T} pays")
	}
}

// The guard: no payment sacrifices a Ramos artifact where its tap pays.
// {1}{R}{R} from two Mountains and Skull of Ramos alone taps the Skull.
func TestAutoTapNeverSacrificesARamosArtifactWhereItsTapPays(t *testing.T) {
	g, me := restrictedBoard(t)
	pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	skull := pushIntrinsicPermanent(g, me, "Skull of Ramos", "Artifact", ramosShape("{B}"), nil)
	autoCast(t, g, me, "Reiterate", "Instant", "{1}{R}{R}", "")
	if !onBattlefieldForTest(g, skull) || !tappedOnBattlefield(t, g, skull) {
		t.Error("Skull of Ramos should pay with its {T} and stay on the battlefield")
	}
}

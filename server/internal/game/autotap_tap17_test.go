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

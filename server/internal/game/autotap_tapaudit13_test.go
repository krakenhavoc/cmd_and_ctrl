package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit13_test.go — tapaudit13, #7292. The held-cards judge
// (heldJudge.payable) asked the ordinary planner with every source, then
// the costed planner (Signets, filter lands) with the cheap sources alone
// (cheapSource). A held card whose payment needs both a filter land's
// chain and a dear source (City of Brass, Mana Confluence, a Talisman's
// coloured mana) read unpayable, though the cast's own costed fallback
// pays it: Aether Storm {3}{U} from Talisman of Hierarchy's {C} into
// Darkwater Catacombs, a Forest and Mana Confluence (seed 70107 r7,
// Etrata, the Silencer).

func ta13jRider(*Game, uuid.UUID, uuid.UUID) error { return nil }

// ta13jBoard is the 70107 r7 board after Etrata's payment: a Forest,
// Talisman of Hierarchy, Darkwater Catacombs and, with `dear`, City of
// Brass standing in for Mana Confluence.
func ta13jBoard(t *testing.T, dear bool) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	pushPlannerSource(g, p, "Forest", "Basic Land — Forest", "", tapAbility("{G}"))
	pushPlannerSource(g, p, "Talisman of Hierarchy", "Artifact", "",
		ManaAbilityShape{TapCost: true, Produced: "{C}", Label: "Add {C}"},
		ManaAbilityShape{TapCost: true, Produced: "{W|B}", Label: "Add {W} or {B}. 1 damage to you", Rider: ta13jRider, RiderSelfDamage: 1})
	pushPlannerSource(g, p, "Darkwater Catacombs", "Land", "",
		ManaAbilityShape{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"})
	if dear {
		pushPlannerSource(g, p, "City of Brass", "Land", "",
			ManaAbilityShape{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: ta13jRider, RiderSelfDamage: 1})
	}
	return g, p
}

// heldPayableForTest is the judge's answer for `cost` from the
// controller's untapped sources.
func heldPayableForTest(t *testing.T, g *Game, p *Player, cost string) bool {
	t.Helper()
	var ok bool
	g.WithWriteLock(func() {
		j := &heldJudge{g: g, controller: p.ID, held: heldCardsFor(g, p.ID, uuid.Nil), base: map[uuid.UUID]bool{}}
		j.sources = heldSourceMemo(g, nil)
		ok = j.payable(heldCard{cost: costFor(t, cost)}, map[uuid.UUID]bool{})
	})
	return ok
}

// The 70107 r7 board after Etrata's payment. The Talisman's {C} funds the Catacombs ({U}{B}); with the Forest and City
// of Brass that is {3}{U}.
func TestHeldJudgePaysAFilterChainWithADearSource(t *testing.T) {
	g, p := ta13jBoard(t, true)

	if !heldPayableForTest(t, g, p, "{3}{U}") {
		t.Error("held {3}{U} read unpayable; the Talisman's {C} into the Catacombs, the Forest and City of Brass pay it")
	}
	if err := castAutoTapped(g, p, "{3}{U}"); err != nil {
		t.Errorf("the cast itself refuses {3}{U}: %v", err)
	}
}

// Guard: with no dear source the judge's answer is the cheap one, and a
// card the board cannot pay still reads unpayable.
func TestHeldJudgeStillRefusesWhatNoSourcePays(t *testing.T) {
	g, p := ta13jBoard(t, false)

	if !heldPayableForTest(t, g, p, "{2}{U}") {
		t.Error("held {2}{U} read unpayable; the Talisman's {C} into the Catacombs and the Forest pay it")
	}
	if heldPayableForTest(t, g, p, "{3}{U}") {
		t.Error("held {3}{U} read payable from three mana")
	}
	g, p = ta13jBoard(t, true)
	if heldPayableForTest(t, g, p, "{4}{U}") {
		t.Error("held {4}{U} read payable from four mana")
	}
}

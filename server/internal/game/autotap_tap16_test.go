package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap16_test.go — tap16.
//
// #7292: the held-card judge (heldJudge.payable) asks the ordinary
// planner, which may use every source, and the costed planner over the
// cheap sources only. A held card whose payment needs both a filter
// land's chain and City of Brass read unpayable, though the payment's own
// costed fallback (autoTapCostedLocked, every candidate) pays it. Seed
// 70107 r7: Aether Storm {3}{U} from Mana Confluence, a Forest, Talisman
// of Hierarchy and Darkwater Catacombs.
//
// The table also holds #7293's sources (autotap_tap16_dear_test.go).

const (
	testTap16Forest    = "test-tap16-forest"
	testTap16Talisman  = "test-tap16-talisman-of-hierarchy"
	testTap16Catacombs = "test-tap16-darkwater-catacombs"
	testTap16City      = "test-tap16-city-of-brass"
	testTap16RotFarm   = "test-tap16-golgari-rot-farm"
	testTap16Karplusan = "test-tap16-karplusan-forest"
	testTap16Swamp     = "test-tap16-swamp"
	testTap16Mountain  = "test-tap16-mountain"
	testTap16Rakdos    = "test-tap16-rakdos-signet"
)

func tap16Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap16Forest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap16Swamp:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		case testTap16Mountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		case testTap16Talisman:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{W|B}", Label: "Add {W} or {B}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTap16Catacombs:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		case testTap16City:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: rider, RiderSelfDamage: 1}}
		case testTap16RotFarm:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}{G}", Label: "Add {B}{G}"}}
		case testTap16Karplusan:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case testTap16Rakdos:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{R}", Label: "{1}, {T}: Add {B}{R}"}}
		}
		return nil
	})
	return g, p
}

// tap16Payable is the judge's answer for `cost` with nothing out.
func tap16Payable(t *testing.T, g *Game, p *Player, cost string) bool {
	t.Helper()
	var ok bool
	g.WithWriteLock(func() {
		j := &heldJudge{g: g, controller: p.ID}
		ok = j.payable(heldCard{cost: costFor(t, cost)}, map[uuid.UUID]bool{})
	})
	return ok
}

// #7292's board: the Talisman's {C} funds Darkwater Catacombs, and its
// {U}{B}, the Forest and City of Brass pay {3}{U}. The payment pays it,
// so the judge reads it payable.
func TestHeldJudgeReadsAFilterChainBesideCityOfBrassPayable(t *testing.T) {
	g, p := tap16Table(t)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap16Forest)
	pushBattlefieldForTest(g, p.ID, "Talisman of Hierarchy", "Artifact", testTap16Talisman)
	pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testTap16Catacombs)
	pushBattlefieldForTest(g, p.ID, "City of Brass", "Land", testTap16City)

	if !tap16Payable(t, g, p, "{3}{U}") {
		t.Error("the judge reads {3}{U} unpayable; the Talisman funds the Catacombs, and City of Brass pays the last mana")
	}
	p.Life = 20
	if err := castAutoTapped(g, p, "{3}{U}"); err != nil {
		t.Fatalf("auto-tapped {3}{U}: %v", err)
	}
}

// The guards: without City of Brass three mana do not pay {3}{U}, and
// with it four mana do not pay {4}{U}.
func TestHeldJudgeStillReadsTooLittleManaUnpayable(t *testing.T) {
	g, p := tap16Table(t)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap16Forest)
	pushBattlefieldForTest(g, p.ID, "Talisman of Hierarchy", "Artifact", testTap16Talisman)
	pushBattlefieldForTest(g, p.ID, "Darkwater Catacombs", "Land", testTap16Catacombs)
	if tap16Payable(t, g, p, "{3}{U}") {
		t.Error("the judge reads {3}{U} payable from three mana")
	}
	pushBattlefieldForTest(g, p.ID, "City of Brass", "Land", testTap16City)
	if tap16Payable(t, g, p, "{4}{U}") {
		t.Error("the judge reads {4}{U} payable from four mana")
	}
}

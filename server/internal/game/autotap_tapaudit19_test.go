package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit19_test.go — tapaudit19, #NNNN. When the first plan
// taps a Keep source (#6690: a utility land, a rock or a mana creature),
// #6834's retry asks the costed planner with every Keep and dear
// candidate left out and returns its plan. That plan's funding was the
// costed planner's first find, unweighed: #6779's dear retry gets
// betterCostedLocked (tap12, #7163) and this one did not.
//
// Bladewing the Risen's {B}{R} beside Restless Vents (a manland, so a
// Keep) funded Rakdos Signet from Sol Ring and floated a {C}, where
// Exotic Orchard funds it exactly and Sol Ring stays (seed 111601 r11).
// Galvanic Key's {3} took a Plains beside two filter lands and left a
// held Warping Wail {1}{C} unpayable, where the second filter pays in the
// Plains' place (seed 112602 r12).

const (
	testTA19SolRing = "test-ta19-sol-ring"
	testTA19Vents   = "test-ta19-restless-vents"
	testTA19Signet  = "test-ta19-rakdos-signet"
	testTA19Orchard = "test-ta19-exotic-orchard"
	testTA19Island  = "test-ta19-island"
	testTA19Plains  = "test-ta19-plains"
	testTA19Horizon = "test-ta19-horizon"
	testTA19Basin   = "test-ta19-gu-filter"
	testTA19Expanse = "test-ta19-wu-filter"
)

func withTA19Catalog(t *testing.T) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTA19SolRing:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "{T}: Add {C}{C}"}}
		case testTA19Vents, testTA19Orchard:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B|R}", Label: "{T}: Add {B} or {R}"}}
		case testTA19Signet:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{R}", Label: "{1}, {T}: Add {B}{R}"}}
		case testTA19Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "{T}: Add {U}"}}
		case testTA19Plains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "{T}: Add {W}"}}
		case testTA19Horizon:
			return []ManaAbilityShape{{TapCost: true, LifeCost: 1, Produced: "{W|U|G|C}", Label: "{T}, Pay 1 life: Add one mana of any type a land you control could produce"}}
		case testTA19Basin:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{G}{U}", Label: "{1}, {T}: Add {G}{U}"}}
		case testTA19Expanse:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{U}", Label: "{1}, {T}: Add {W}{U}"}}
		}
		return nil
	})
	// A manland's animation and a utility land's other row make each a
	// Keep source (#6690).
	utility := ActivatedAbilityShape{
		Label:  "{1}, {T}: This land does something other than make mana.",
		Cost:   AbilityCost{},
		Effect: func(*Game, *StackItem) error { return nil },
	}
	stubActivatedFor(t, testTA19Vents, utility)
	stubActivatedFor(t, testTA19Horizon, utility)
}

// ta19BladewingBoard is seed 111601 r11's untapped mana: Sol Ring,
// Restless Vents, Rakdos Signet and Exotic Orchard. The hand is empty.
func ta19BladewingBoard(t *testing.T, vents bool) (g *Game, p *Player, sol, ventsID, signet, orchard uuid.UUID) {
	t.Helper()
	withTA19Catalog(t)
	g, p = restrictedBoard(t)
	sol = pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", testTA19SolRing)
	if vents {
		ventsID = pushBattlefieldForTest(g, p.ID, "Restless Vents", "Land", testTA19Vents)
	}
	signet = pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testTA19Signet)
	orchard = pushBattlefieldForTest(g, p.ID, "Exotic Orchard", "Land", testTA19Orchard)
	return g, p, sol, ventsID, signet, orchard
}

// The board as filed: the Orchard funds the Signet, whose {B}{R} pays.
// Sol Ring and the Vents stay untapped, and nothing floats.
func TestAutoTapFundsASignetFromALandNotSolRingBesideAManland(t *testing.T) {
	g, p, sol, vents, signet, orchard := ta19BladewingBoard(t, true)
	if _, err := tryAutoCast(g, p, "Test Pump", "Instant", "{B}{R}"); err != nil {
		t.Fatalf("auto-tapped {B}{R}: %v", err)
	}
	if tappedForDearTest(g, sol) {
		t.Error("Sol Ring was tapped to fund the Signet, floating a {C}: Exotic Orchard funds it exactly")
	}
	if !tappedForDearTest(g, signet) || !tappedForDearTest(g, orchard) {
		t.Errorf("Signet tapped = %v, Orchard tapped = %v, want both", tappedForDearTest(g, signet), tappedForDearTest(g, orchard))
	}
	if tappedForDearTest(g, vents) {
		t.Error("Restless Vents was tapped: the Orchard and the Signet pay without it")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: with no Keep source on the board, the costed fallback's
// plan is weighed already (betterCostedLocked), and it pays the same way.
func TestAutoTapFundsASignetFromALandWithNoManlandAsBefore(t *testing.T) {
	g, p, sol, _, signet, orchard := ta19BladewingBoard(t, false)
	if _, err := tryAutoCast(g, p, "Test Pump", "Instant", "{B}{R}"); err != nil {
		t.Fatalf("auto-tapped {B}{R}: %v", err)
	}
	if tappedForDearTest(g, sol) {
		t.Error("Sol Ring was tapped to fund the Signet")
	}
	if !tappedForDearTest(g, signet) || !tappedForDearTest(g, orchard) {
		t.Errorf("Signet tapped = %v, Orchard tapped = %v, want both", tappedForDearTest(g, signet), tappedForDearTest(g, orchard))
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Seed 112602 r12's mana: an Island, a Plains, Horizon of Progress ({T},
// pay 1 life: any type a land you control could produce, {C} included;
// its draw row makes it a Keep), Overflowing Basin ({1}: {G}{U}) and
// Skycloud Expanse ({1}: {W}{U}), with Warping Wail {1}{C} held. {3} is
// one basic into a filter and one of its mana into the other, so the
// other basic and Horizon stay untapped and pay the Wail. The Keep
// retry's plan tapped both basics and one filter, leaving Horizon and a
// filter it can only fund, which makes no {C}. Galvanic Key's own {T}
// isn't modelled: the cost is a {3} cast.
func TestAutoTapKeepsAHeldColorlessCardPayableBesideTwoFilters(t *testing.T) {
	withTA19Catalog(t)
	g, p := restrictedBoard(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTA19Island)
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTA19Plains)
	horizon := pushBattlefieldForTest(g, p.ID, "Horizon of Progress", "Land", testTA19Horizon)
	basin := pushBattlefieldForTest(g, p.ID, "Overflowing Basin", "Land", testTA19Basin)
	expanse := pushBattlefieldForTest(g, p.ID, "Skycloud Expanse", "Land", testTA19Expanse)
	pushHandSpell(p, "Warping Wail", "Instant", "{1}{C}")
	if _, err := tryAutoCast(g, p, "Test Relic", "Artifact", "{3}"); err != nil {
		t.Fatalf("auto-tapped {3}: %v", err)
	}
	if tappedForDearTest(g, horizon) {
		t.Error("Horizon of Progress was tapped (1 life); the basics and the filters pay {3}")
	}
	if tappedForDearTest(g, island) && tappedForDearTest(g, plains) {
		t.Error("both basics were tapped: Horizon's {C} is left with nothing to pay the held Warping Wail's {1}")
	}
	if !tappedForDearTest(g, basin) || !tappedForDearTest(g, expanse) {
		t.Errorf("Basin tapped = %v, Expanse tapped = %v, want both (one basic funds one, a filter's mana the other)",
			tappedForDearTest(g, basin), tappedForDearTest(g, expanse))
	}
	if p.Life != 40 {
		t.Errorf("life = %d, want 40: nothing pays life", p.Life)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

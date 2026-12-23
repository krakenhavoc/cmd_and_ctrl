package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap20_keep_test.go — #7435 (tapaudit19). #6834's Keep retry
// (autoTapTopUpMemoLocked) asked the costed planner with every Keep and
// dear candidate left out and returned its first find unweighed, where
// #6779's dear retry, #7030's plan and the costed fallback all get
// betterCostedLocked. So Sol Ring funded Rakdos Signet and floated a
// {C} where Exotic Orchard funds it, and a {3} beside two filter lands
// tapped the Plains a held {1}{C} needed.

const (
	testTap20SolRing  = "test-7435-sol-ring"
	testTap20Rakdos   = "test-7435-rakdos-signet"
	testTap20Orchard  = "test-7435-exotic-orchard"
	testTap20Vents    = "test-7435-restless-vents"
	testTap20Island   = "test-7435-island"
	testTap20Plains   = "test-7435-plains"
	testTap20Basin    = "test-7435-overflowing-basin"
	testTap20Skycloud = "test-7435-skycloud-expanse"
	testTap20Horizon  = "test-7435-horizon-of-progress"
	testTap20Swamp    = "test-7435-swamp"
	testTap20Mountain = "test-7435-mountain"
)

func tap20KeepTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap20SolRing:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}"}}
		case testTap20Rakdos:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{B}{R}", Label: "{1}, {T}: Add {B}{R}"}}
		case testTap20Orchard:
			// Exotic Orchard, against opponents whose lands make every colour.
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any colour"}}
		case testTap20Vents:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B|R}", Label: "Add {B} or {R}"}}
		case testTap20Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap20Plains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		case testTap20Swamp:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		case testTap20Mountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		case testTap20Basin:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{G}{U}", Label: "{1}, {T}: Add {G}{U}"}}
		case testTap20Skycloud:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{U}", Label: "{1}, {T}: Add {W}{U}"}}
		case testTap20Horizon:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, LifeCost: 1, Produced: "{W|U}", Label: "Pay 1 life: Add {W} or {U}"},
			}
		}
		return nil
	})
	utility := ActivatedAbilityShape{
		Label:  "{1}, {T}, Sacrifice this: Draw a card.",
		Cost:   AbilityCost{Tap: true},
		Effect: func(*Game, *StackItem) error { return nil },
	}
	// Restless Vents' animation and Horizon of Progress's draw: each is a
	// Keep (#6690) the payment should leave untapped.
	stubActivatedFor(t, testTap20Vents, utility)
	stubActivatedFor(t, testTap20Horizon, utility)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

// 111601 r11: Bladewing the Risen's {B}{R} from Sol Ring, Rakdos Signet,
// Exotic Orchard and Restless Vents, with nothing held. The first plan
// taps the Vents (a Keep); the retry without it funded the Signet from
// Sol Ring and floated a {C}. Exotic Orchard funds it instead: Sol Ring
// and the Vents stay untapped and nothing floats.
func TestAutoTapFundsASignetFromExoticOrchardBesideSolRingAndAManland(t *testing.T) {
	g, p := tap20KeepTable(t)
	sol := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", testTap20SolRing)
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testTap20Rakdos)
	orchard := pushBattlefieldForTest(g, p.ID, "Exotic Orchard", "Land", testTap20Orchard)
	vents := pushBattlefieldForTest(g, p.ID, "Restless Vents", "Land", testTap20Vents)

	if err := castAutoTapped(g, p, "{B}{R}"); err != nil {
		t.Fatalf("auto-tapped {B}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Exotic Orchard": orchard, "Rakdos Signet": signet},
		map[string]uuid.UUID{"Sol Ring": sol, "Restless Vents": vents})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// 112602 r12: Galvanic Key's {3} from an Island, a Plains, Overflowing
// Basin, Skycloud Expanse and Horizon of Progress, with Warping Wail
// {1}{C} held. The first plan taps the Horizon (a Keep); the retry
// without it paid Island → Basin and the Plains. A basic → Basin →
// Skycloud pays the same and leaves the other basic and the Horizon's
// {C} for Warping Wail.
func TestAutoTapLeavesABasicAndAHorizonLandForAHeldColorlessSpell(t *testing.T) {
	g, p := tap20KeepTable(t)
	island := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap20Island)
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap20Plains)
	basin := pushBattlefieldForTest(g, p.ID, "Overflowing Basin", "Land", testTap20Basin)
	sky := pushBattlefieldForTest(g, p.ID, "Skycloud Expanse", "Land", testTap20Skycloud)
	horizon := pushBattlefieldForTest(g, p.ID, "Horizon of Progress", "Land", testTap20Horizon)
	pushHandSpell(p, "Warping Wail", "Instant", "{1}{C}")
	life := p.Life

	if err := castAutoTapped(g, p, "{3}"); err != nil {
		t.Fatalf("auto-tapped {3}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Overflowing Basin": basin, "Skycloud Expanse": sky},
		map[string]uuid.UUID{"Horizon of Progress": horizon})
	// Either basic funds the chain; the other stays for Warping Wail's {1}.
	if tappedForTest(g, island) == tappedForTest(g, plains) {
		t.Errorf("Island tapped %v, Plains tapped %v: want exactly one basic tapped",
			tappedForTest(g, island), tappedForTest(g, plains))
	}
	if p.Life != life {
		t.Errorf("life %d, want %d", p.Life, life)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: no Keep source on the board, so the Keep retry never runs.
// {B}{R} from Sol Ring, Rakdos Signet and Exotic Orchard is paid by the
// costed fallback, already weighed: the Orchard funds the Signet and Sol
// Ring stays untapped.
func TestAutoTapSolRingAndOrchardBesideASignetNoKeep(t *testing.T) {
	g, p := tap20KeepTable(t)
	sol := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", testTap20SolRing)
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testTap20Rakdos)
	orchard := pushBattlefieldForTest(g, p.ID, "Exotic Orchard", "Land", testTap20Orchard)

	if err := castAutoTapped(g, p, "{B}{R}"); err != nil {
		t.Fatalf("auto-tapped {B}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Exotic Orchard": orchard, "Rakdos Signet": signet},
		map[string]uuid.UUID{"Sol Ring": sol})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard for the plain plan (tapaudit10): where a Swamp and a
// Mountain pay {B}{R}, the retry still takes them over any Signet chain,
// and the manland stays untapped.
func TestAutoTapKeepRetryStillTakesThePlainLands(t *testing.T) {
	g, p := tap20KeepTable(t)
	vents := pushBattlefieldForTest(g, p.ID, "Restless Vents", "Land", testTap20Vents)
	sol := pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", testTap20SolRing)
	signet := pushBattlefieldForTest(g, p.ID, "Rakdos Signet", "Artifact", testTap20Rakdos)
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap20Swamp)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap20Mountain)

	if err := castAutoTapped(g, p, "{B}{R}"); err != nil {
		t.Fatalf("auto-tapped {B}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Swamp": swamp, "Mountain": mountain},
		map[string]uuid.UUID{"Sol Ring": sol, "Rakdos Signet": signet, "Restless Vents": vents})
}

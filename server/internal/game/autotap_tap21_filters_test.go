package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap21_filters_test.go — tap21's audit (seed 7520200, round 17),
// #7247's shape: two Odyssey filters, and the payment spends the land
// that should fund the one whose colours a held card needs.

const (
	testTap21bMossfire = "test-tap21-mossfire-valley"
	testTap21bDivide   = "test-tap21-sunscorched-divide"
	testTap21bFellwar  = "test-tap21-fellwar-stone"
	testTap21bPlaza    = "test-tap21-plaza"
	testTap21bGarden   = "test-tap21-temple-garden"
)

func tap21bTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap21Mount:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		case testTap21Forest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap21Plains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		case testTap21bMossfire:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{R}{G}", Label: "{1}, {T}: Add {R}{G}"}}
		case testTap21bDivide:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{R}{W}", Label: "{1}, {T}: Add {R}{W}"}}
		case testTap21bFellwar:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}
		case testTap21bPlaza:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
		case testTap21bGarden:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G|W}", Label: "Add {G} or {W}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

// 7520200 r17: Bishop of Rebirth {3}{W}{W} from a Mountain, a Forest, a
// Plains, Temple Garden, Plaza of Harmony, Fellwar Stone, Mossfire
// Valley and Sunscorched Divide, with Dauntless Veteran {1}{W}{W} and
// Freedom Fighter Recruit {1}{R} held. The engine tapped the Mountain
// for {R} and left Sunscorched Divide with only Fellwar Stone to fund
// it: {R}{W}, one {W}, and the Veteran can't be cast. The Forest funds
// Mossfire Valley in the Mountain's place, the same five permanents, and
// the Mountain funds the Divide: {R}{W} and Fellwar's {W} pay the
// Veteran.
func TestAutoTapLeavesTheMountainForSunscorchedDivideBesideMossfire(t *testing.T) {
	g, p := tap21bTable(t)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap21Mount)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap21Forest)
	divide := pushBattlefieldForTest(g, p.ID, "Sunscorched Divide", "Land", testTap21bDivide)
	fellwar := pushBattlefieldForTest(g, p.ID, "Fellwar Stone", "Artifact", testTap21bFellwar)
	pushBattlefieldForTest(g, p.ID, "Plaza of Harmony", "Land", testTap21bPlaza)
	pushBattlefieldForTest(g, p.ID, "Temple Garden", "Land — Forest Plains", testTap21bGarden)
	pushBattlefieldForTest(g, p.ID, "Mossfire Valley", "Land", testTap21bMossfire)
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap21Plains)
	pushTypedCardToHandWithCost(p, "Dauntless Veteran", "Creature", "{1}{W}{W}")
	pushTypedCardToHandWithCost(p, "Freedom Fighter Recruit", "Creature", "{1}{R}")

	if err := castAutoTapped(g, p, "{3}{W}{W}"); err != nil {
		t.Fatalf("auto-tapped {3}{W}{W}: %v", err)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"Mountain": mountain, "Sunscorched Divide": divide, "Fellwar Stone": fellwar})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: the same board with no card held. Nothing is at stake, so
// the plain plan stands: the Mountain is tapped, and both filters and
// Fellwar Stone stay untapped.
func TestAutoTapPaysBishopWithNothingHeldAsBefore(t *testing.T) {
	g, p := tap21bTable(t)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap21Mount)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap21Forest)
	divide := pushBattlefieldForTest(g, p.ID, "Sunscorched Divide", "Land", testTap21bDivide)
	fellwar := pushBattlefieldForTest(g, p.ID, "Fellwar Stone", "Artifact", testTap21bFellwar)
	pushBattlefieldForTest(g, p.ID, "Plaza of Harmony", "Land", testTap21bPlaza)
	pushBattlefieldForTest(g, p.ID, "Temple Garden", "Land — Forest Plains", testTap21bGarden)
	mossfire := pushBattlefieldForTest(g, p.ID, "Mossfire Valley", "Land", testTap21bMossfire)
	pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap21Plains)

	if err := castAutoTapped(g, p, "{3}{W}{W}"); err != nil {
		t.Fatalf("auto-tapped {3}{W}{W}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Mountain": mountain},
		map[string]uuid.UUID{"Sunscorched Divide": divide, "Mossfire Valley": mossfire, "Fellwar Stone": fellwar})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

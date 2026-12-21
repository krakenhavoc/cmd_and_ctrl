package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit8_twins_test.go — two boards from tapaudit8 (#3615): a
// bounce land that pays both pips alone tapped beside one of two basics of
// its colour (#7091), and a Treasure cracked where two dual lands pay on a
// board with no Signet (#7092).

const (
	testTwinsChamber  = "test-7091-simic-growth-chamber"
	testTwinsGarrison = "test-7091-boros-garrison"
	testTwinsForest   = "test-7091-forest"
	testTwinsMountain = "test-7091-mountain"
	testDearVault     = "test-7092-vault-of-champions"
	testDearSeating   = "test-7092-spectator-seating"
	testDearSolRing   = "test-7092-sol-ring"
)

func twinsTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTwinsChamber:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}{U}", Label: "Add {G}{U}"}}
		case testTwinsGarrison:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}{W}", Label: "Add {R}{W}"}}
		case testTwinsForest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTwinsMountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		case testDearVault:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|B}", Label: "Add {W} or {B}"}}
		case testDearSeating:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|W}", Label: "Add {R} or {W}"}}
		case testDearSolRing:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	return g, g.Seats[0]
}

func tappedNames(g *Game, controller uuid.UUID) map[uuid.UUID]bool {
	out := map[uuid.UUID]bool{}
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.Tapped {
			out[c.InstanceID] = true
		}
	}
	return out
}

// Growth Spiral (seed 38006 r6) and Lightning Helix (seed 38913 r6), #7091:
// a bounce land beside TWO basics of one of its colours. The planner booked
// a basic for that colour and the bounce land for the other, floating the
// bounce land's second mana. Leaving one basic out let the planner take
// the other, which scores the same, so the held-cards climb never moved;
// with one basic it did. The bounce land alone pays.
func TestAutoTapPaysWithABounceLandAloneBesideTwoBasicsOfItsColour(t *testing.T) {
	for _, tc := range []struct {
		name, karoo, basic, cost string
		held                     []string
	}{
		{"Growth Spiral", testTwinsChamber, testTwinsForest, "{G}{U}", nil},
		{"Growth Spiral, held Polygoyf", testTwinsChamber, testTwinsForest, "{G}{U}", []string{"{2}{G}"}},
		{"Lightning Helix", testTwinsGarrison, testTwinsMountain, "{R}{W}", nil},
		{"Lightning Helix, held cards", testTwinsGarrison, testTwinsMountain, "{R}{W}", []string{"{W}", "{3}{R}{W}"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, p := twinsTable(t)
			karoo := pushBattlefieldForTest(g, p.ID, "Bounce Land", "Land", tc.karoo)
			pushBattlefieldForTest(g, p.ID, "Basic", "Basic Land", tc.basic)
			pushBattlefieldForTest(g, p.ID, "Basic", "Basic Land", tc.basic)
			for _, h := range tc.held {
				pushHandSpell(p, "Held "+h, "Creature", h)
			}
			if err := castAutoTapped(g, p, tc.cost); err != nil {
				t.Fatalf("auto-tapped %s: %v", tc.cost, err)
			}
			tapped := tappedNames(g, p.ID)
			if !tapped[karoo] || len(tapped) != 1 {
				t.Errorf("%d permanents tapped (bounce land tapped: %v), want the bounce land alone", len(tapped), tapped[karoo])
			}
			if n := p.ManaPool.Total(); n != 0 {
				t.Errorf("%d mana floating, want none", n)
			}
		})
	}
}

// The guard: the bounce land beside one basic, which the climb reached
// before #7091, still pays alone.
func TestAutoTapPaysWithABounceLandAloneBesideOneBasic(t *testing.T) {
	g, p := twinsTable(t)
	karoo := pushBattlefieldForTest(g, p.ID, "Simic Growth Chamber", "Land", testTwinsChamber)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTwinsForest)
	if err := castAutoTapped(g, p, "{G}{U}"); err != nil {
		t.Fatalf("auto-tapped {G}{U}: %v", err)
	}
	if tapped := tappedNames(g, p.ID); !tapped[karoo] || len(tapped) != 1 {
		t.Errorf("%d permanents tapped, want the Chamber alone", len(tapped))
	}
}

// Anguished Unmaking (seed 38704 r4), #7092: Vault of Champions ({W} or
// {B}), Spectator Seating ({R} or {W}), Sol Ring, a Mountain and a Treasure
// pay {1}{W}{B}. The coloured pass booked the Vault for {W}, so the
// Treasure was the only {B} left and was cracked. #6779's retry asks only
// the costed planner, which finds nothing on a board with no Signet. The
// Seating's {W}, the Vault's {B} and the Mountain pay, and the Treasure
// stays, with or without held cards.
func TestAutoTapCracksNoTreasureWhereTwoDualLandsPay(t *testing.T) {
	for _, held := range [][]string{nil, {"{2}{W}", "{4}{B}", "{1}{B}{R}", "{1}{B}{B}"}} {
		g, p := twinsTable(t)
		vault := pushBattlefieldForTest(g, p.ID, "Vault of Champions", "Land", testDearVault)
		seating := pushBattlefieldForTest(g, p.ID, "Spectator Seating", "Land", testDearSeating)
		pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", testDearSolRing)
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTwinsMountain)
		treasure := pushTreasures(g, p, 1)[0]
		for _, h := range held {
			pushHandSpell(p, "Held "+h, "Creature", h)
		}
		if err := castAutoTapped(g, p, "{1}{W}{B}"); err != nil {
			t.Fatalf("held %v: auto-tapped {1}{W}{B}: %v", held, err)
		}
		if _, ok := g.cardInZoneLocked(g.Battlefield, treasure); !ok {
			t.Errorf("held %v: the Treasure was cracked; the Seating and the Vault pay {W}{B}", held)
		}
		if tapped := tappedNames(g, p.ID); !tapped[vault] || !tapped[seating] {
			t.Errorf("held %v: Vault tapped %v, Seating tapped %v; want both", held, tapped[vault], tapped[seating])
		}
	}
}

// The guard: with no second source of {W}, the Treasure is the only way to
// pay {W}{B} beside the Vault, and it is still cracked.
func TestAutoTapStillCracksATreasureNoDualLandSpares(t *testing.T) {
	g, p := twinsTable(t)
	pushBattlefieldForTest(g, p.ID, "Vault of Champions", "Land", testDearVault)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTwinsMountain)
	treasure := pushTreasures(g, p, 1)[0]
	if err := castAutoTapped(g, p, "{1}{W}{B}"); err != nil {
		t.Fatalf("auto-tapped {1}{W}{B}: %v", err)
	}
	if _, ok := g.cardInZoneLocked(g.Battlefield, treasure); ok {
		t.Error("the Treasure is still on the battlefield; it is the only second source of {W} or {B}")
	}
}

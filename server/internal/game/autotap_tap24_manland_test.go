package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap24_manland_test.go — tap24's turn audit (seed 7621705 r16):
// an activation's payment tapped the permanent whose ability it paid
// for. Restless Vinestalk's {3}{G}{U} animation took Vinestalk's own
// mana, so the 5/5 it became was tapped and could neither attack nor
// block, while Lumbering Falls, another manland, paid the same.

const (
	testTap24bVine   = "test-tap24b-restless-vinestalk"
	testTap24bFalls  = "test-tap24b-lumbering-falls"
	testTap24bForest = "test-tap24b-forest"
	testTap24bIsland = "test-tap24b-island"
)

func tap24bTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap24bVine, testTap24bFalls:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{G}", Label: "Add {G}"},
				{TapCost: true, Produced: "{U}", Label: "Add {U}"},
			}
		case testTap24bForest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap24bIsland:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	return g, g.Seats[0]
}

// pushManlandForTest puts a land with a mana-costed animation (no {T})
// on the battlefield.
func pushManlandForTest(g *Game, p *Player, name, oracleID, cost string) uuid.UUID {
	c := NewCard(name, p.ID)
	c.TypeLine = "Land"
	c.OracleID = oracleID
	c.Controller = p.ID
	c.ActivatedAbilities = []ActivatedAbilityShape{{
		Label:  cost + ": this land becomes a creature until end of turn",
		Cost:   AbilityCost{Mana: cost},
		Effect: func(g *Game, item *StackItem) error { return nil },
	}}
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

// Restless Vinestalk's {3}{G}{U} from two Forests, two Islands, Lumbering
// Falls and Vinestalk itself: one manland must tap, and it is the Falls.
// The board is laid out both ways round, since which of two equal Keep
// sources the planner met first used to decide it.
func TestAutoTapPaysAManlandsAnimationWithTheOtherManland(t *testing.T) {
	for _, vineFirst := range []bool{true, false} {
		g, p := tap24bTable(t)
		var vine, falls uuid.UUID
		if vineFirst {
			vine = pushManlandForTest(g, p, "Restless Vinestalk", testTap24bVine, "{3}{G}{U}")
			falls = pushManlandForTest(g, p, "Lumbering Falls", testTap24bFalls, "{2}{G}{U}")
		} else {
			falls = pushManlandForTest(g, p, "Lumbering Falls", testTap24bFalls, "{2}{G}{U}")
			vine = pushManlandForTest(g, p, "Restless Vinestalk", testTap24bVine, "{3}{G}{U}")
		}
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap24bForest)
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap24bForest)
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap24bIsland)
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap24bIsland)

		if err := g.ActivateCatalogAbility(p.ID, vine, 0, ActivateAbilityParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("vineFirst=%v: auto-tapped {3}{G}{U}: %v", vineFirst, err)
		}
		if tappedForTest(g, vine) {
			t.Errorf("vineFirst=%v: Restless Vinestalk was tapped to pay its own animation; Lumbering Falls pays the same", vineFirst)
		}
		if !tappedForTest(g, falls) {
			t.Errorf("vineFirst=%v: Lumbering Falls should pay the fifth mana", vineFirst)
		}
	}
}

// The guard: when nothing else pays, the activating permanent still
// taps for its own ability. Ordering only, so no activation the engine
// paid before is refused.
func TestAutoTapStillTapsTheManlandWhenNothingElsePays(t *testing.T) {
	g, p := tap24bTable(t)
	vine := pushManlandForTest(g, p, "Restless Vinestalk", testTap24bVine, "{3}{G}{U}")
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap24bForest)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap24bForest)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap24bIsland)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap24bIsland)

	if err := g.ActivateCatalogAbility(p.ID, vine, 0, ActivateAbilityParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped {3}{G}{U}: %v", err)
	}
	if !tappedForTest(g, vine) {
		t.Errorf("Restless Vinestalk is the fifth mana and should tap")
	}
}

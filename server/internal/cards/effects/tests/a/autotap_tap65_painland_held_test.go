package testsa

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap65_painland_held_test.go — tap65 (#8555). Beside Mana
// Confluence or City of Brass, a {1}{U} was paid with a Forest and
// Yavimaya Coast's painful {U}: 1 life, and the held {G} then costs
// Confluence's life too. Confluence's {U} and the Coast's painless {C}
// pay the same point now, and the Forest stays to pay the {G} for free
// (#8184's rule, which the held-cards climb never reached: leaving the
// Forest out had the planner book the Coast's {U} and Confluence's {1},
// two points, which the thrift rule refuses).

type tap65PainCard struct{ name, typeLine, oracle string }

var (
	tap65PForest     = tap65PainCard{"Forest", "Basic Land — Forest", "b34bb2dc-c1af-4d77-b0b3-a0fb342a5fc6"}
	tap65PConfluence = tap65PainCard{"Mana Confluence", "Land", effectstest.ManaConfluenceOracle}
	tap65PCity       = tap65PainCard{"City of Brass", "Land", effectstest.CityOfBrassOracle}
	tap65PCoast      = tap65PainCard{"Yavimaya Coast", "Land", "40b36bc6-c185-4bda-99e7-0118953c2c97"}
)

// tap65PainPay seats `board` in seat 0's precombat main with an instant
// costing `held` in hand (none when empty), auto-taps a sorcery costing
// `cost`, resolves nothing, and returns the names of the permanents it
// tapped and the life paid as the cost (City of Brass's damage waits on
// the stack and is not in it).
func tap65PainPay(t *testing.T, board []tap65PainCard, held, cost string) ([]string, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMainOf(t, g, 0)
	p := g.Seats[0]
	p.Hand.Cards = nil
	for _, c := range board {
		effectstest.PushCatalogPermanent(g, p.ID, c.name, c.typeLine, c.oracle, false)
	}
	if held != "" {
		effectstest.HandSpell(p, "Held", "Instant", held)
	}
	life := p.Life
	id := effectstest.HandSpell(p, "Paid", "Sorcery", cost)
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped %s: %v", cost, err)
	}
	var tapped []string
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p.ID && c.Tapped {
			tapped = append(tapped, c.Name)
		}
	}
	return tapped, life - p.Life
}

func TestAutoTapKeepsTheForestForAHeldGreenCardBesideManaConfluence(t *testing.T) {
	tapped, life := tap65PainPay(t, []tap65PainCard{tap65PForest, tap65PConfluence, tap65PCoast}, "{G}", "{1}{U}")
	if slices.Contains(tapped, "Forest") || len(tapped) != 2 || life != 1 {
		t.Errorf("{1}{U} tapped %v for %d life; want Mana Confluence's {U} and the Coast's {C} for 1, the Forest kept for the held {G}", tapped, life)
	}
}

func TestAutoTapKeepsTheForestForAHeldGreenCardBesideCityOfBrass(t *testing.T) {
	tapped, _ := tap65PainPay(t, []tap65PainCard{tap65PForest, tap65PCity, tap65PCoast}, "{G}", "{1}{U}")
	if slices.Contains(tapped, "Forest") || len(tapped) != 2 {
		t.Errorf("{1}{U} tapped %v; want City of Brass and the Coast's {C}, the Forest kept for the held {G}", tapped)
	}
}

func TestAutoTapKeepsTheForestForAHeldGreenCardBesideTwoCoasts(t *testing.T) {
	tapped, life := tap65PainPay(t, []tap65PainCard{tap65PForest, tap65PConfluence, tap65PCoast, tap65PCoast}, "{G}", "{2}{U}")
	if slices.Contains(tapped, "Forest") || len(tapped) != 3 || life != 1 {
		t.Errorf("{2}{U} tapped %v for %d life; want Mana Confluence's {U} and both Coasts' {C} for 1, the Forest kept", tapped, life)
	}
}

// Guard: with nothing held the payment is the one that pays least: the
// Forest and the Coast's {U}, 1 life, as on develop.
func TestAutoTapPaysForestAndCoastWithNothingHeld(t *testing.T) {
	tapped, life := tap65PainPay(t, []tap65PainCard{tap65PForest, tap65PConfluence, tap65PCoast}, "", "{1}{U}")
	if !slices.Contains(tapped, "Forest") || len(tapped) != 2 || life != 1 {
		t.Errorf("{1}{U} with nothing held tapped %v for %d life; want the Forest and the Coast for 1", tapped, life)
	}
}

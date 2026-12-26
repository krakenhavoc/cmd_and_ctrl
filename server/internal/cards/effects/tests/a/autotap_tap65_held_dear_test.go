package testsa

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap65_held_dear_test.go — tap65 (#8556). The held-cards judge
// counted a held card that only a Treasure could pay for as payable for
// free (tap48's painless count spends no life, but it did crack a
// Treasure), and the costed climb returned early without asking whether
// the held cards stayed payable for free. Beside Sol Ring, Twilight Mire,
// a Forest and Watery Grave, a {3}{B} funded the Mire from Watery Grave's
// {B} and left a held {U} to the Treasure (or to Mana Confluence's life),
// where the Forest's {G} funds the Mire and Watery Grave stays for the {U}.

type tap65Card struct{ name, typeLine, oracle string }

var (
	tap65Forest      = tap65Card{"Forest", "Basic Land — Forest", "b34bb2dc-c1af-4d77-b0b3-a0fb342a5fc6"}
	tap65SolRing     = tap65Card{"Sol Ring", "Artifact", "6ad8011d-3471-4369-9d68-b264cc027487"}
	tap65WateryGrave = tap65Card{"Watery Grave", "Land — Island Swamp", "fc9ec820-4245-4a96-b009-5308a818ca58"}
	tap65Mire        = tap65Card{"Twilight Mire", "Land", "db623754-e078-4030-ba07-818803c348a8"}
	tap65Confluence  = tap65Card{"Mana Confluence", "Land", effectstest.ManaConfluenceOracle}
)

// tap65Pay seats `board` and `treasures` Treasures in seat 0's precombat
// main with one instant costing `held` in hand (none when empty),
// auto-taps a sorcery costing `cost`, and returns the names of the
// permanents it tapped, the mana left floating and the life paid.
func tap65Pay(t *testing.T, board []tap65Card, treasures int, held, cost string) ([]string, int, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMainOf(t, g, 0)
	p := g.Seats[0]
	p.Hand.Cards = nil
	for _, c := range board {
		effectstest.PushCatalogPermanent(g, p.ID, c.name, c.typeLine, c.oracle, false)
	}
	if treasures > 0 {
		g.WithWriteLock(func() { _ = g.CreateTokenForEffect(p.ID, effects.TreasureToken(), treasures) })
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
	return tapped, p.ManaPool.Total(), life - p.Life
}

func TestAutoTapKeepsWateryGraveForAHeldBlueCardBesideATreasure(t *testing.T) {
	board := []tap65Card{tap65Forest, tap65SolRing, tap65WateryGrave, tap65Mire}
	tapped, float, _ := tap65Pay(t, board, 1, "{U}", "{3}{B}")
	if slices.Contains(tapped, "Watery Grave") || !slices.Contains(tapped, "Forest") || len(tapped) != 3 || float != 0 {
		t.Errorf("{3}{B} beside a Treasure tapped %v, floated %d; want Sol Ring, the Forest and Twilight Mire, Watery Grave kept for the held {U}", tapped, float)
	}
}

func TestAutoTapKeepsWateryGraveForAHeldBlueCardBesideManaConfluence(t *testing.T) {
	board := []tap65Card{tap65Forest, tap65SolRing, tap65WateryGrave, tap65Mire, tap65Confluence}
	tapped, float, life := tap65Pay(t, board, 0, "{U}", "{3}{B}")
	if slices.Contains(tapped, "Watery Grave") || !slices.Contains(tapped, "Forest") || len(tapped) != 3 || float != 0 || life != 0 {
		t.Errorf("{3}{B} beside Mana Confluence tapped %v, floated %d, paid %d life; want Sol Ring, the Forest and Twilight Mire", tapped, float, life)
	}
}

// The guard from the issue: with neither, the Forest already funds the Mire.
func TestAutoTapKeepsWateryGraveForAHeldBlueCardWithNothingDear(t *testing.T) {
	board := []tap65Card{tap65Forest, tap65SolRing, tap65WateryGrave, tap65Mire}
	tapped, _, _ := tap65Pay(t, board, 0, "{U}", "{3}{B}")
	if slices.Contains(tapped, "Watery Grave") {
		t.Errorf("{3}{B} tapped %v; want Watery Grave kept for the held {U}", tapped)
	}
}

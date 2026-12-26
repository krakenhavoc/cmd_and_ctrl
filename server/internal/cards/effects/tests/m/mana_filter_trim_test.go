package testsm

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mana_filter_trim_test.go — tap64 (#8546). Beside a Treasure, the
// auto-tapper's cheap costed retry (#6779) paid {B}{R} with a Swamp,
// Twilight Mire and Gruul Signet and floated a {G}, where the Swamp's
// {B} into Graven Cairns pays exactly. The climb that weighs a costed
// plan left out one planned permanent at a time and the planner booked
// the Signet again, so the two-permanent plan was never tried.

type tap64Card struct{ name, typeLine, oracle string }

var (
	tap64Swamp      = tap64Card{"Swamp", "Basic Land — Swamp", "56719f6a-1a6c-4c0a-8d21-18f7d7350b68"}
	tap64BloodCrypt = tap64Card{"Blood Crypt", "Land — Swamp Mountain", "43985bbc-a0f6-4812-984e-392bc8562633"}
	tap64Mire       = tap64Card{"Twilight Mire", "Land", "db623754-e078-4030-ba07-818803c348a8"}
	tap64Cairns     = tap64Card{"Graven Cairns", "Land", "5004b84a-33b7-4f6f-b2c2-7086b9087535"}
	tap64Gruul      = tap64Card{"Gruul Signet", "Artifact", "d36e0c9f-c025-4dfe-9644-9cad2461ce38"}
)

// tap64Pay seats `board` (in battlefield order) and `treasures` Treasure
// tokens in seat 0's precombat main with an empty hand, auto-taps a
// sorcery costing `cost`, and returns the names of the permanents it
// tapped and the mana left floating.
func tap64Pay(t *testing.T, board []tap64Card, treasures int, cost string) ([]string, int) {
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
	return tapped, p.ManaPool.Total()
}

func TestAutoTapFundsOneFilterLandExactlyBesideATreasure(t *testing.T) {
	for _, tc := range []struct {
		name  string
		board []tap64Card
	}{
		{"issue's order", []tap64Card{tap64Swamp, tap64Mire, tap64Gruul, tap64Cairns}},
		{"Cairns first", []tap64Card{tap64Swamp, tap64Cairns, tap64Mire, tap64Gruul}},
		{"Blood Crypt", []tap64Card{tap64BloodCrypt, tap64Mire, tap64Gruul, tap64Cairns}},
	} {
		tapped, float := tap64Pay(t, tc.board, 1, "{B}{R}")
		if len(tapped) != 2 || float != 0 || !strings.Contains(strings.Join(tapped, ","), "Graven Cairns") {
			t.Errorf("%s: {B}{R} tapped %v and floated %d; want the land and Graven Cairns, nothing floating", tc.name, tapped, float)
		}
	}
}

// The guard: with no Treasure the payment was already exact.
func TestAutoTapFundsOneFilterLandExactlyWithNoTreasure(t *testing.T) {
	tapped, float := tap64Pay(t, []tap64Card{tap64Swamp, tap64Mire, tap64Gruul, tap64Cairns}, 0, "{B}{R}")
	if len(tapped) != 2 || float != 0 {
		t.Errorf("{B}{R} tapped %v and floated %d; want two permanents, nothing floating", tapped, float)
	}
}

// The same climb, on rocks (tap64): two Talismans of Impulse, Fire-Lit
// Thicket, Rakdos Signet and Sol Ring paid {1}{G}{G} by funding the Signet
// from Sol Ring and floating its other {C}, where a Talisman's {C} funds
// it exactly and Sol Ring stays untapped.
func TestAutoTapFundsASignetFromATalismanBesideSolRing(t *testing.T) {
	impulse := tap64Card{"Talisman of Impulse", "Artifact", "f2ccc9e8-8e92-4f8c-8728-8c748630e0dd"}
	thicket := tap64Card{"Fire-Lit Thicket", "Land", "d99a1d9a-7721-4331-bf22-1c6ee0bd825a"}
	rakdos := tap64Card{"Rakdos Signet", "Artifact", "3adb7681-977f-4a32-9ec8-51481b958268"}
	solRing := tap64Card{"Sol Ring", "Artifact", "6ad8011d-3471-4369-9d68-b264cc027487"}
	tapped, float := tap64Pay(t, []tap64Card{impulse, impulse, thicket, rakdos, solRing}, 0, "{1}{G}{G}")
	if len(tapped) != 3 || float != 0 || strings.Contains(strings.Join(tapped, ","), "Sol Ring") {
		t.Errorf("{1}{G}{G} tapped %v and floated %d; want a Talisman, the Thicket and the Signet, nothing floating", tapped, float)
	}
}

package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// costed_big_row_keep_test.go — tap51 (#8275). A land with a plain row and a
// costed row whose output is computed from the board was tapped for the
// plain row to pay a generic pip a basic paid as well. That spends the
// big row: Nykthos's {C} for a {1} beside three Islands at devotion 4
// left 3 mana, where an Island left 4. Such a land now ranks as a
// utility land (#6690's Keep), so a plain source pays first.

func tap51KeepIslands(n int) [][3]string {
	out := make([][3]string, n)
	for i := range out {
		out[i] = [3]string{"Island", "Basic Land — Island", tap45Island}
	}
	return out
}

func tap51KeepDevotion(g *game.Game, p *game.Player, cost string) {
	g.Battlefield.PushTop(game.Card{
		InstanceID: uuid.New(), Name: "Devotion", TypeLine: "Enchantment", ManaCost: cost,
		Owner: p.ID, Controller: p.ID,
	})
}

func tap51KeepUntapped(g *game.Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if !tap45Tapped(g, id) {
			n++
		}
	}
	return n
}

func TestAutoTapPaysAGenericPipBesideNykthosWithABasic(t *testing.T) {
	g, p, ids := tap45Board(t, append(tap51KeepIslands(3), [3]string{"Nykthos, Shrine to Nyx", "Legendary Land", tap45Nykthos})...)
	tap51KeepDevotion(g, p, "{U}{U}{U}{U}")
	tap51KeepCast(t, g, p, "{1}")
	if tap45Tapped(g, ids["Nykthos, Shrine to Nyx"][0]) {
		t.Error("Nykthos tapped for its {C}: two Islands could have funded its {2} for four {U}")
	}
	if n := tap51KeepUntapped(g, ids["Island"]); n != 2 {
		t.Errorf("%d Islands untapped, want 2", n)
	}
	// And the four {U} are still there: a {U}{U}{U}{U} instant casts after it.
	tap51KeepCast(t, g, p, "{U}{U}{U}{U}")
}

func TestAutoTapPaysAGenericPipBesideCabalStrongholdWithABasic(t *testing.T) {
	g, p, ids := tap45Board(t, append(tap45Swamps(5), [3]string{"Cabal Stronghold", "Land", tap45Stronghold})...)
	tap51KeepCast(t, g, p, "{1}")
	if tap45Tapped(g, ids["Cabal Stronghold"][0]) {
		t.Error("Cabal Stronghold tapped for its {C} beside five Swamps")
	}
	// Four Swamps left: three fund the Stronghold for five {B}, one more.
	tap51KeepCast(t, g, p, "{B}{B}{B}{B}{B}{B}")
}

// Guards: Nykthos alone still pays a {1}, and a held card's colour still
// decides over the Keep (#3604): with devotion 0 and a held {U}, the
// Island stays and Nykthos's {C} pays.
func TestAutoTapBigRowKeepGuards(t *testing.T) {
	g, p, ids := tap45Board(t, [3]string{"Nykthos, Shrine to Nyx", "Legendary Land", tap45Nykthos})
	tap51KeepCast(t, g, p, "{1}")
	if !tap45Tapped(g, ids["Nykthos, Shrine to Nyx"][0]) {
		t.Error("Nykthos alone: want its {C} to pay {1}")
	}

	g, p, ids = tap45Board(t, append(tap51KeepIslands(1), [3]string{"Nykthos, Shrine to Nyx", "Legendary Land", tap45Nykthos})...)
	effectstest.HandSpell(p, "Held Blue", "Instant", "{U}")
	tap51KeepCast(t, g, p, "{1}")
	if tap45Tapped(g, ids["Island"][0]) {
		t.Error("devotion 0, held {U}: the Island was tapped for a {1} Nykthos's {C} pays")
	}
}

func tap51KeepCast(t *testing.T, g *game.Game, p *game.Player, cost string) {
	t.Helper()
	spell := effectstest.HandSpell(p, "Probe Spell", "Instant", cost)
	if err := g.CastSpell(p.ID, spell, game.CastSpellParams{AutoTap: true}); err != nil {
		t.Fatalf("%s: %v", cost, err)
	}
}

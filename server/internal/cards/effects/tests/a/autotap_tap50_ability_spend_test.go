package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap50_ability_spend_test.go — tap50 (#8226). The held-cards
// judge planned a held on-board ability with no spend context, so it
// read restricted mana that may pay the ability as paying nothing.
// Secluded Courtyard (Elf) pays an Elf creature spell or an ability of
// an Elf: with a Forest, Ezuri on the battlefield ({G}: regenerate
// another target Elf) and a held {B} Elf, a {1} tapped the Courtyard and
// stranded the Elf, where the Forest pays it and the Courtyard still
// pays either the Elf or Ezuri's {G}.

const (
	tap50EzuriOracle = "6734497c-16f0-4c4b-ba24-337333511fc6"
)

// tap50Board seats a restricted land and a Forest (in either order),
// Ezuri, a held {B} Elf and a {1} artifact in seat 0's main phase.
func tap50Board(t *testing.T, restrictedFirst bool, restricted func(g *game.Game, me *game.Player) uuid.UUID) (g *game.Game, me *game.Player, land, forest, elf, relic uuid.UUID) {
	t.Helper()
	g, me, _ = effectstest.SpendTable(t)
	if restrictedFirst {
		land = restricted(g, me)
	}
	forest = effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	if !restrictedFirst {
		land = restricted(g, me)
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Ezuri, Renegade Leader", "Legendary Creature — Elf Warrior", tap50EzuriOracle, false)
	elf = effectstest.HandSpell(me, "Test Elf", "Creature — Elf", "{B}")
	relic = effectstest.HandSpell(me, "Test Relic", "Artifact", "{1}")
	return g, me, land, forest, elf, relic
}

func tap50Courtyard(t *testing.T) func(g *game.Game, me *game.Player) uuid.UUID {
	return func(g *game.Game, me *game.Player) uuid.UUID {
		return effectstest.PushNamedTribePermanent(t, g, me.ID, "Secluded Courtyard", "Land", effectstest.SecludedCourtyardOracle, "Elf")
	}
}

// The filed board: the Forest pays the {1}, and the Courtyard casts the
// held Elf.
func TestAutoTapKeepsSecludedCourtyardBesideAHeldElfAbility(t *testing.T) {
	for _, first := range []bool{true, false} {
		g, me, courtyard, forest, elf, relic := tap50Board(t, first, tap50Courtyard(t))
		tap41Cast(t, g, me, relic, "the {1} artifact")
		assertTapped(t, g, courtyard, false, "Secluded Courtyard")
		assertTapped(t, g, forest, true, "the Forest")
		effectstest.ResolveTopOfStack(t, g)
		tap41Cast(t, g, me, elf, "the held {B} Elf")
	}
}

// Guard: a Courtyard naming Goblin pays neither the Elf nor Ezuri's
// ability, so its {C} pays the {1} and the Forest is kept for Ezuri.
func TestAutoTapStillSpendsACourtyardOfAnotherTypeBesideAHeldElfAbility(t *testing.T) {
	goblin := func(g *game.Game, me *game.Player) uuid.UUID {
		return effectstest.PushNamedTribePermanent(t, g, me.ID, "Secluded Courtyard", "Land", effectstest.SecludedCourtyardOracle, "Goblin")
	}
	for _, first := range []bool{true, false} {
		g, me, courtyard, forest, _, relic := tap50Board(t, first, goblin)
		tap41Cast(t, g, me, relic, "the {1} artifact")
		assertTapped(t, g, courtyard, true, "Secluded Courtyard (Goblin)")
		assertTapped(t, g, forest, false, "the Forest")
	}
}

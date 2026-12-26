package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap62_arch_test.go — tap62 (#8503). #6690's Keep holds a land
// with a non-mana ability back, so a plain land pays first. Arch of
// Orazca's draw is "Activate only if you have the city's blessing" (CR
// 602.5b): without the blessing the Arch is a plain {C} land, and keeping
// it back spent a coloured land on a generic, so that colour was gone
// for the rest of the turn. Ordering only (#1212).

const (
	tap62ArchOracle    = "3bb518ff-399b-4ce7-b9ad-a1d563dd7792"
	tap62SolRingOracle = "6ad8011d-3471-4369-9d68-b264cc027487"
	tap62MarshOracle   = "390f1b56-264e-4336-83be-dc1fe79bfdcf"
)

// tap62ArchBoard seats a Rakdos commander in the command zone (`cmdr`
// is its cost; empty means it can't be cast, so it is not a held card),
// the city's blessing as `blessing` says, and `lands` in order. It
// returns the game, the seat and each land's id by position.
func tap62ArchBoard(t *testing.T, cmdr string, blessing bool, lands ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	effectstest.RiderGiveImportedCommander(g, me, "Rakdos Commander", cmdr, []string{"B", "R"})
	me.CitysBlessing = blessing
	var ids []uuid.UUID
	for _, name := range lands {
		switch name {
		case "Arch of Orazca":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Land", tap62ArchOracle, false))
		case "Sol Ring":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", tap62SolRingOracle, false))
		case "Smoldering Marsh":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Land — Swamp Mountain", tap62MarshOracle, false))
		default:
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+name, "", false))
		}
	}
	return g, me, ids
}

func tap62Cast(t *testing.T, g *game.Game, me *game.Player, cost string) {
	t.Helper()
	spell := effectstest.HandSpell(me, "Probe Sorcery", "Sorcery", cost)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped cast of %s: %v", cost, err)
	}
}

// The issue's first board, in both orders: {1}{B} from Arch of Orazca, a
// Swamp and a Mountain is the Arch and the Swamp, and the Mountain's {R}
// stays open.
func TestTap62ArchWithoutBlessingPaysGenericBeforeAColouredLand(t *testing.T) {
	for _, order := range [][]string{
		{"Arch of Orazca", "Swamp", "Mountain"},
		{"Swamp", "Mountain", "Arch of Orazca"},
	} {
		g, me, ids := tap62ArchBoard(t, "", false, order...)
		tap62Cast(t, g, me, "{1}{B}")
		for i, name := range order {
			assertTapped(t, g, ids[i], name != "Mountain", name)
		}
	}
}

// {3} from three Swamps and the Arch keeps a Swamp's {B}.
func TestTap62ArchWithoutBlessingKeepsASwamp(t *testing.T) {
	g, me, ids := tap62ArchBoard(t, "", false, "Swamp", "Swamp", "Swamp", "Arch of Orazca")
	tap62Cast(t, g, me, "{3}")
	assertTapped(t, g, ids[3], true, "Arch of Orazca")
	untapped := 0
	for _, id := range ids[:3] {
		if c, ok := effectstest.AangCardOnBF(g, id); ok && !c.Tapped {
			untapped++
		}
	}
	if untapped != 1 {
		t.Fatalf("%d Swamps left untapped, want 1: the Arch pays one of the {3}", untapped)
	}
}

// With the commander's {R}{R} held, a lone {1} was Sol Ring (one {C}
// floats away); the Arch pays it exactly.
func TestTap62ArchWithoutBlessingPaysALoneGenericBeforeSolRing(t *testing.T) {
	g, me, ids := tap62ArchBoard(t, "{R}{R}", false, "Mountain", "Sol Ring", "Smoldering Marsh", "Arch of Orazca")
	tap62Cast(t, g, me, "{1}")
	assertTapped(t, g, ids[3], true, "Arch of Orazca")
	assertTapped(t, g, ids[1], false, "Sol Ring")
	if n := effectstest.PoolSize(g, me.ID); n != 0 {
		t.Fatalf("%d mana floating after a {1}, want 0", n)
	}
}

// The guard: with the city's blessing the draw can be activated, so the
// Arch is a utility land again and the plain lands pay. tap63 (#8507):
// only while the lands left can still fund its {5}, so the board has
// seven of them.
func TestTap62ArchWithBlessingStaysBack(t *testing.T) {
	g, me, ids := tap62ArchBoard(t, "", true, "Arch of Orazca", "Swamp", "Mountain", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp")
	tap62Cast(t, g, me, "{1}{B}")
	assertTapped(t, g, ids[0], false, "Arch of Orazca")
	tapped := 0
	for _, id := range ids[1:] {
		if c, ok := effectstest.AangCardOnBF(g, id); ok && c.Tapped {
			tapped++
		}
	}
	if tapped != 2 {
		t.Fatalf("%d lands tapped for {1}{B}, want 2", tapped)
	}
}

// tap63 (#8507): with the blessing but nothing left to fund the {5}
// after the payment, keeping the Arch back keeps nothing: it pays the
// generic, and the Mountain's {R} stays open.
func TestTap63ArchWithBlessingButNoFiveLeftPays(t *testing.T) {
	g, me, ids := tap62ArchBoard(t, "", true, "Arch of Orazca", "Swamp", "Mountain")
	tap62Cast(t, g, me, "{1}{B}")
	assertTapped(t, g, ids[0], true, "Arch of Orazca")
	assertTapped(t, g, ids[1], true, "Swamp")
	assertTapped(t, g, ids[2], false, "Mountain")
}

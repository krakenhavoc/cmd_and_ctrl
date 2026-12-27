package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap49_together_test.go — tap49 (#8211): with Nyxbloom Ancient
// out, a {4}{G}{U} was paid with Command Tower and Tropical Island. Each
// held blue card was still payable on its own from the Island's
// {U}{U}{U}, but Opposition and Mana Drain together need four blue. The
// swap step returned at once because every held card was payable,
// without asking whether they were payable together, so Tropical Island
// and a Forest, which keep the Tower for the second blue spell, were
// never tried.

const (
	tap49NyxbloomOracle     = "8b610f8f-c8dd-4eeb-bc6e-3bc706d5f63e"
	tap49CommandTowerOracle = "0895c9b7-ae7d-4bb3-af17-3b75deb50a25"
	tap49TropicalOracle     = "74b7fe23-5d3a-4092-8d78-7c0eba8f6f73"
)

// tap49TowerBoard seats Nyxbloom Ancient, Command Tower and Tropical
// Island (pushed first, so the planner meets them first), three Forests
// and an Island, under a Simic commander in the command zone, with a
// {4}{G}{U} creature in hand.
func tap49TowerBoard(t *testing.T) (g *game.Game, me *game.Player, tower, tropical, spell uuid.UUID) {
	t.Helper()
	g, me, _ = effectstest.SpendTable(t)
	effectstest.RiderGiveImportedCommander(g, me, "Simic Commander", "", []string{"G", "U"})
	effectstest.PushCatalogPermanent(g, me.ID, "Nyxbloom Ancient", "Enchantment Creature — Elemental", tap49NyxbloomOracle, false)
	tower = effectstest.PushCatalogPermanent(g, me.ID, "Command Tower", "Land", tap49CommandTowerOracle, false)
	tropical = effectstest.PushCatalogPermanent(g, me.ID, "Tropical Island", "Land — Forest Island", tap49TropicalOracle, false)
	for _, name := range []string{"Forest", "Forest", "Forest", "Island"} {
		effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+name, "", false)
	}
	spell = effectstest.HandSpell(me, "Simic Creature", "Creature", "{4}{G}{U}")
	return g, me, tower, tropical, spell
}

// The Tower stays for the second blue spell, and both are cast.
func TestAutoTapKeepsCommandTowerSoTwoHeldBlueSpellsAreCastTogether(t *testing.T) {
	g, me, tower, _, spell := tap49TowerBoard(t)
	opposition := effectstest.HandSpell(me, "Opposition", "Instant", "{2}{U}{U}")
	drain := effectstest.HandSpell(me, "Mana Drain", "Instant", "{U}{U}")
	effectstest.HandSpell(me, "Mystic Remora", "Instant", "{U}")
	effectstest.HandSpell(me, "Nature's Lore", "Sorcery", "{1}{G}")
	effectstest.HandSpell(me, "Thragtusk", "Creature", "{4}{G}")
	tap44Cast(t, g, me, spell, "the {4}{G}{U} creature")
	assertTapped(t, g, tower, false, "Command Tower")
	effectstest.ResolveTopOfStack(t, g)
	tap44Cast(t, g, me, opposition, "the {2}{U}{U} after the creature")
	tap44Cast(t, g, me, drain, "the {U}{U} after the {2}{U}{U}")
}

// Guard: with one blue card held, the Island pays for it whichever plan
// is taken, so tap49's held-together step changes nothing. tap67 (#8575):
// the coloured pass now ranks a basic's row before the same pip's row on a
// permanent that makes more colours, so a Forest and the Island pay where
// board order used to tap the Tower and the Tropical first. Two taps
// either way, and the two {G}/{U} sources stay open.
func TestAutoTapWithOneHeldBlueSpellIsUnchanged(t *testing.T) {
	g, me, tower, tropical, spell := tap49TowerBoard(t)
	effectstest.HandSpell(me, "Mana Drain", "Instant", "{U}{U}")
	tap44Cast(t, g, me, spell, "the {4}{G}{U} creature")
	assertTapped(t, g, tower, false, "Command Tower")
	assertTapped(t, g, tropical, false, "Tropical Island")
}

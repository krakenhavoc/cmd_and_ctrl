package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap100_combat_keep_test.go — tap100 (#9909). Labyrinth of
// Skophos is a utility land (#6690): a plain land pays before it. tap63's
// futile-keep check (#8507) asked whether its ability had a legal target
// now, and "target attacking or blocking creature" has none outside
// combat, so on its controller's main phase the Labyrinth always read as
// futile and paid a generic in a Plains's place. Tapped on its
// controller's turn it stays tapped through every opponent's combat,
// which is when it is used. The board is from the Blame Game precon
// (probe board 1, with a third Mountain for its Clifftop Retreat).

const labyrinthOfSkophosOracle = "9ec5a487-d8ed-459a-8f58-56f6e9a2dfe8"

var (
	tap100Labyrinth = tap74Source{"Labyrinth of Skophos", "Land", labyrinthOfSkophosOracle}
	tap100Plains    = tap74Source{"Plains", "Basic Land — Plains", ""}
)

// Four lands stay untapped besides the Labyrinth's own: its {4} is still
// payable, so a Plains pays the {1}.
func TestAutoTapKeepsLabyrinthOfSkophosForACombatLater(t *testing.T) {
	g, me, ids := tap74Board(t, tap100Plains, tap100Labyrinth, tap74Mountain, tap100Plains, tap100Plains, tap74Mountain, tap74Mountain)
	showdown := effectstest.HandCardOf(g, me, "Spectacular Showdown", "Sorcery", "{1}{R}", "")
	if err := g.CastSpell(me.ID, showdown, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if tap74Tapped(g, ids["Labyrinth of Skophos"]) {
		t.Error("Labyrinth of Skophos paid the {1}: a Plains pays it, and the four lands left still pay the Labyrinth's {4} in an opponent's combat")
	}
}

// Only two lands stay untapped besides the Labyrinth: its {4} is out of
// reach whatever the payment does, so tap63's rule still taps it and
// keeps the coloured lands.
func TestAutoTapStillSpendsLabyrinthOfSkophosItCantFund(t *testing.T) {
	g, me, ids := tap74Board(t, tap100Labyrinth, tap74Mountain, tap100Plains, tap100Plains)
	spell := effectstest.HandCardOf(g, me, "Test Spell", "Sorcery", "{1}{R}", "")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if !tap74Tapped(g, ids["Labyrinth of Skophos"]) {
		t.Error("Labyrinth of Skophos stayed untapped with two Plains beside it: its {4} can't be paid, so a Plains was spent for nothing")
	}
}

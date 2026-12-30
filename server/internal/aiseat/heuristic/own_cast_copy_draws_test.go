package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_cast_copy_draws_test.go is Config.CastCopiesCountOwnDraws (#10256):
// the copies a cast's engines make draw its own declared draw too.

func withoutCopyOwnDraws() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.CastCopiesCountOwnDraws = false
	return c
}

// cruiseUnderStorm is seed 17910804's seq 2755 in small: the bot's
// sorcery draws three (Treasure Cruise), with Veyran and Thousand-Year
// Storm out and eight instants and sorceries cast before it this turn. No
// you_cast row of the bot's draws a card.
func cruiseUnderStorm(t *testing.T, lib int, engines ...protocol.CardView) aiseat.Input {
	t.Helper()
	in := withOwnLibrary(engineTable(t, 3, nil, engines...), lib)
	in.View.Seats[0].SpellsCastThisTurn = 8
	for i := range in.View.Seats[0].Hand.Cards {
		if c := &in.View.Seats[0].Hand.Cards[i]; c.InstanceID == cardID(1) {
			c.Name = "Treasure Cruise"
			c.Purpose = &protocol.PurposeView{Draws: 3}
		}
	}
	return in
}

func TestACastWhoseCopiesDrawPastTheLibraryIsRefused(t *testing.T) {
	tys := copyEngine(cardID(800), "Thousand-Year Storm", protocol.CastPayoffView{Spells: "instant_or_sorcery", CopiesEarlierCasts: true})
	// Eight earlier casts, each copy doubled by Veyran: sixteen copies and
	// the original draw 51.
	if v := valueOfMove(t, heuristic.New(), cruiseUnderStorm(t, 40, veyran(cardID(701)), tys), 1); !lostCast(v) {
		t.Errorf("at 40 cards the cast drawing 51 scored %.2f; want it refused", v)
	}
	if v := valueOfMove(t, heuristic.New(), cruiseUnderStorm(t, 60, veyran(cardID(701)), tys), 1); lostCast(v) {
		t.Errorf("at 60 cards the cast drawing 51 scored %.2f; want it priced", v)
	}
	// Without Veyran: eight copies, 27 cards.
	if v := valueOfMove(t, heuristic.New(), cruiseUnderStorm(t, 40, tys), 1); lostCast(v) {
		t.Errorf("without Veyran at 40 cards the cast drawing 27 scored %.2f; want it priced", v)
	}
	// Without a copy engine the original's draw is libraryDraws' alone.
	if v := valueOfMove(t, heuristic.New(), cruiseUnderStorm(t, 40, veyran(cardID(701))), 1); lostCast(v) {
		t.Errorf("without Thousand-Year Storm the cast drawing 3 scored %.2f; want it priced", v)
	}
	if v := valueOfMove(t, heuristic.NewWithConfig(withoutCopyOwnDraws()), cruiseUnderStorm(t, 40, veyran(cardID(701)), tys), 1); lostCast(v) {
		t.Errorf("with CastCopiesCountOwnDraws off the cast scored %.2f; the test no longer shows the difference", v)
	}
}

func TestCastCopiesCountOwnDrawsDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().CastCopiesCountOwnDraws {
		t.Error("DefaultConfig has CastCopiesCountOwnDraws off")
	}
	if heuristic.BaselineConfig().CastCopiesCountOwnDraws {
		t.Error("BaselineConfig has CastCopiesCountOwnDraws on")
	}
}

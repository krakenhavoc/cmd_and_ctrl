package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// wins_game_purpose_internal_test.go — #8277: a WinsGame declaration is refused without what its kind counts.
func TestWinConditionProblem(t *testing.T) {
	ok := []game.WinCondition{
		{Kind: game.WinLifeAtLeast, N: 40},
		{Kind: game.WinSelfCountersAtLeast, N: 20, Counter: "growth"},
		{Kind: game.WinControlsAtLeast, N: 20, Type: "Artifact"},
		{Kind: game.WinDevotionCoversLibrary, Color: "U"},
		{Kind: game.WinDrawFromEmptyLibrary},
		{Kind: game.WinSecondCast},
	}
	for _, w := range ok {
		if msg := effects.WinConditionProblem(w); msg != "" {
			t.Errorf("%+v refused: %s", w, msg)
		}
	}
	bad := []game.WinCondition{
		{Kind: game.WinLifeAtLeast},
		{Kind: game.WinSelfCountersAtLeast, N: 20},
		{Kind: game.WinControlsAtLeast, N: 20},
		{Kind: game.WinDevotionCoversLibrary, Color: "X"},
		{Kind: "wins_sometimes"},
	}
	for _, w := range bad {
		if effects.WinConditionProblem(w) == "" {
			t.Errorf("%+v accepted", w)
		}
	}
}

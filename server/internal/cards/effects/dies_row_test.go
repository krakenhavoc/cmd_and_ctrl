package effects_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6611: the "when this dies" constructors mark their row Dies, which
// rides the row to the wire for the bot; an enters trigger does not.
func TestWhenThisDiesMarksItsRow(t *testing.T) {
	noop := func(*game.Game, *game.StackItem) error { return nil }
	if !effects.WhenThisDies("X — dies", noop).Dies {
		t.Error("WhenThisDies: Dies is false")
	}
	if !effects.WhenThisEntersOrDies("X — enters or dies", noop).Dies {
		t.Error("WhenThisEntersOrDies: Dies is false")
	}
	if effects.On(game.EventETB, effects.Self, "X — enters", noop).Dies {
		t.Error("an enters trigger: Dies is true")
	}
}

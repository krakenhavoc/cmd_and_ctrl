package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7080: a Food's "{2}, {T}, Sacrifice: You gain 3 life" declares its
// life, on the token and on the row Gourmand's Talent grants.
func TestFoodDeclaresItsLife(t *testing.T) {
	want := game.Purpose{Answers: game.AnswerValue, LifeGain: 3}
	rows := game.AbilityRowsOf(effects.FoodToken())
	if len(rows) != 1 || rows[0].Purpose.LifeGain != 3 || rows[0].Purpose.Answers != game.AnswerValue {
		t.Errorf("the Food token's rows are %+v, want one declaring %+v", rows, want)
	}
	if p := effects.Cmdr2S18FoodSacrificeAbility().Purpose; p.LifeGain != 3 || p.Answers != game.AnswerValue {
		t.Errorf("the granted Food row declares %+v, want %+v", p, want)
	}
}

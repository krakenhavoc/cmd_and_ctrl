package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Circuits Act — Sorcery {2}{R} (Unfinity, S82 gap7 batch f024):
//
//	"Roll three six-sided dice. For each different result, create a 1/1
//	 white Clown Robot artifact creature token."
//
// The three dice are one roll (one instruction); the tokens are the number of
// distinct results among the kept dice, so doubles and triples make fewer.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "14421f6a-2cd6-4438-9ac9-dc06d2c7befb",
		Name:         "Circuits Act",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.RollDice{Sides: 6, N: 3, Then: circuitsActRolled}.Apply(ctx)
		},
	})
}

var circuitsActRolled = effects.CardTail("dice/circuits-act", func(ctx *effects.Context, o game.TailOutcome) error {
	seen := map[int]bool{}
	for _, r := range o.Rolls {
		seen[r] = true
	}
	if len(seen) == 0 {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("1/1 white Clown Robot artifact"), N: len(seen)}.Apply(ctx)
})

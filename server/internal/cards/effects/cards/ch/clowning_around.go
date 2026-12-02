package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Clowning Around — Sorcery {1}{W} (Unfinity, S82 gap7 batch f024):
//
//	"Create two 1/1 white Clown Robot artifact creature tokens, then roll a
//	 six-sided die. If the result is equal to or less than the number of
//	 Robots you control, create a 1/1 white Clown Robot artifact creature
//	 token."
//
// The Robots are counted as the die's result is settled, with the two new
// tokens on the battlefield (every Robot you control, not only Clown Robots).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9ae778b4-f8dd-4dec-b949-5b8c29120512",
		Name:         "Clowning Around",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if err := (effects.CreateToken{Template: effects.TokenCard("1/1 white Clown Robot artifact"), N: 2}).Apply(ctx); err != nil {
				return err
			}
			return effects.RollDice{Sides: 6, N: 1, Then: clowningAroundRolled}.Apply(ctx)
		},
	})
}

var clowningAroundRolled = effects.CardTail("dice/clowning-around", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	if effects.DiceResult(o) > effects.CountYouControl(ctx, effects.HasSubtype("Robot")) {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("1/1 white Clown Robot artifact"), N: 1}.Apply(ctx)
})

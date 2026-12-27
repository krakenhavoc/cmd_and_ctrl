package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Syphon Soul — Sorcery {2}{B} (Conspiracy, S82 gap batch c015, #5557):
//
//	"Syphon Soul deals 2 damage to each other player. You gain life equal to
//	 the damage dealt this way."
//
// Corrupt's keyed damage-then-total walk over every other player: the life is the
// damage actually dealt, after prevention and doubling, so a prevented point
// gains nothing. Every opponent still in the game is hit, in one damage event.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d47e55a6-7a16-4ed9-a94b-f1575588ee9e",
		Name:         "Syphon Soul",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var victims []uuid.UUID
			victims = append(victims, ctx.OtherPlayers()...)
			if len(victims) == 0 {
				return nil
			}
			return ctx.Game.DealDamageEachKeyedForEffect(ctx.Source(), victims, 2, ctx.Tail(effects.GainLifeEqualToDamageDealt))
		},
	})
}

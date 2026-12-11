package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Inflame — Instant {R} (Prophecy, #5617):
//
//	"Inflame deals 2 damage to each creature dealt damage this turn."
//
// The creatures are the set that had been dealt damage as Inflame resolves
// (DealtDamageThisTurn reads the turn's damage events: damage that was fully
// prevented does not count, and a creature that left and came back is a new
// object that was dealt none, CR 400.7). All of them are dealt the damage
// together; Inflame itself is the source (CR 120.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8426bdb6-b002-4d27-9eaf-d7f8353aa7e8",
		Name:         "Inflame",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 2, Partial: true}}, game.AnswerRemove),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DamageEachMatching(ctx, effects.And(effects.Creature(), effects.DealtDamageThisTurn()), 2)
		},
	})
}

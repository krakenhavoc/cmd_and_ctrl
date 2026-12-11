package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Call to Glory — Instant {1}{W} (Champions of Kamigawa, S82 #5603):
//
//	"Untap all creatures you control. Samurai creatures you control get +1/+1
//	 until end of turn."
//
// In printed order: every creature the caster controls untaps, then the
// Samurai among them (the set fixed as it resolves, CR 611.2c) get +1/+1 for
// the turn. "Samurai" is a word of the spell's text (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b01d24d5-79d0-401f-99f5-da036628dd39",
		Name:         "Call to Glory",
		Purpose:      game.Purpose{Answers: game.AnswerPump | game.AnswerCombatGrant},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var ids []uuid.UUID
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.Controller == ctx.Controller() && c.IsCreature() {
					ids = append(ids, c.InstanceID)
				}
			}
			if err := effects.UntapEach(ctx, ids); err != nil {
				return err
			}
			samurai := ctx.TextSubtype("Samurai")
			return effects.UntilEndOfTurn(ctx, uuid.Nil, func(_ *game.Game, caster uuid.UUID, c game.Card) bool {
				return c.IsCreature() && c.Controller == caster && c.HasSubtypeWord(samurai)
			}, "Call to Glory — Samurai +1/+1", game.ModifyPTMod(1, 1))
		},
	})
}

package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Establishing Shot — Instant {R} (Unknown Event, S82 gap7 f056, #6479):
//
//	"Establishing Shot deals 2 damage to any target. If this is the first
//	 spell you've cast this game, it deals 3 damage instead."
//
// The first spell is read off the player's FirstSpellCast, the object stamped
// as the first cast completed (CR 601.2i; First Contact's reading): it is
// this spell when it names this card. A copy is not cast and never counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cc5acc2c-e2be-4cd0-bd75-02ba4a702c79",
		Name:         "Establishing Shot",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 2)), game.AnswerRemove),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			amount := 2
			if p := ctx.Game.PlayerByIDForEffect(ctx.Controller()); p != nil && p.FirstSpellCast.ID == item.SourceCardID {
				amount = 3
			}
			return effects.DamageToFirstTarget(amount)(ctx.Game, item)
		},
	})
}

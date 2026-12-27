package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flame Burst — Instant {1}{R} (Odyssey, S82 gap batch d014, #5613):
//
//	"Flame Burst deals X damage to any target, where X is 2 plus the number of
//	 cards named Flame Burst in all graveyards."
//
// X is counted as the spell resolves (CR 608.2h), with the spell itself still
// on the stack, so it does not count itself; a Flame Burst cast from a
// graveyard is not counted either, having moved to the stack. Names are read
// by OldB560CardsNamedInEachGraveyard. A target that has become illegal makes
// the spell fizzle (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "37e44e1c-481d-4f5d-b76b-036f40e9124e",
		Name:         "Flame Burst",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Damage: 2})},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			return effects.DealDamage{
				Source: ctx.Source(),
				Target: item.Targets[0].ID,
				Amount: 2 + effects.OldB560CardsNamedInEachGraveyard(ctx.Game, "Flame Burst"),
			}.Apply(ctx)
		},
	})
}

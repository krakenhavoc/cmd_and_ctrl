package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Arc Blade — Sorcery {3}{R}{R} (Future Sight, S82, #5594):
//
//	"Arc Blade deals 2 damage to any target. Exile Arc Blade with three time
//	 counters on it.
//	 Suspend 3—{2}{R}"
//
// Rift Bolt's damage with the shared "exile this spell with N time counters"
// tail (Inspiring Refrain): the card that reached exile is suspended, so it
// counts down again and is cast free when the last counter goes (CR 702.62).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "2c7c42e1-b097-4443-aa02-1f1dfcbb9732",
		Name:           "Arc Blade",
		Completeness:   effects.CompletenessFull,
		Targets:        effects.TargetAny(),
		Purpose:        effects.ForTargets(effects.DamageToTarget(0, 2)),
		SpecialActions: []game.SpecialAction{effects.Suspend(3, "{2}{R}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.DamageToFirstTargetStep(2)(item, ctx); err != nil {
				return err
			}
			return effects.Cmdr2S40ExileWithTimeCounters(ctx, 3)
		},
	})
}

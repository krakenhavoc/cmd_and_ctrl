package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sunfire Balm — Instant {2}{W} (Onslaught, S82, #5610):
//
//	"Prevent the next 4 damage that would be dealt to any target this turn.
//	 Cycling {1}{W}
//	 When you cycle this card, you may prevent the next 1 damage that would
//	 be dealt to any target this turn."
//
// Both halves are one shield (PreventNextDamage) on a player or permanent that
// absorbs damage from any source for the rest of the turn (CR 615.7), the
// spell's for 4 and the cycling trigger's for 1. The trigger fires from the
// graveyard once the card is cycled (CR 702.29c) and asks its controller
// whether to prevent as it goes on the stack, after the target is chosen.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "61d2f269-8674-4429-a07c-59972afd9ede",
		Name:         "Sunfire Balm",
		Purpose:      game.Purpose{Answers: game.AnswerPrevent},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.PreventNextDamageToFirstTarget(ctx, 4, "Sunfire Balm — prevent the next 4 damage")
		},
		Activated: []effects.ActivatedAbility{effects.Cycling("{1}{W}")},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(effects.InGraveyard(effects.On(game.EventCycle, effects.Self,
				"Sunfire Balm — you may prevent the next 1 damage that would be dealt to any target this turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PreventNextDamageToFirstTarget(effects.NewContext(g, item), 1, "Sunfire Balm — prevent the next 1 damage")
				})), effects.TargetAny()),
				"Sunfire Balm — prevent the next 1 damage that would be dealt to the target?"),
		},
	})
}

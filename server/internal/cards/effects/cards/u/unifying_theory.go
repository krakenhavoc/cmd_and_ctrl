package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Unifying Theory — Enchantment {1}{U} (Odyssey, #5613):
//
//	"Whenever a player casts a spell, that player may pay {2}. If the player does,
//	 they draw a card."
//
// Rhystic Study's cast trigger turned around: it fires on every spell, whoever
// casts it, and the caster is asked to pay {2}; paid, the caster (not the
// enchantment's controller) draws.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "77c923ac-98f1-437c-a711-8c265756e53b",
		Name:         "Unifying Theory",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventCast},
			Key:     "Unifying Theory — that player may pay {2}; if they do, they draw a card",
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.MayPay{
					Chooser:  ctx.Trigger().Event.Actor,
					Cost:     "{2}",
					Question: "Unifying Theory — pay {2} to draw a card?",
					Then:     effects.OldD023UnifyingTheoryPaid,
				}.Apply(ctx)
			},
		}},
	})
}

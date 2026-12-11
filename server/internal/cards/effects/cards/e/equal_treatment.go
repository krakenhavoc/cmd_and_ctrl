package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Equal Treatment — Instant {1}{W} (Betrayers of Kamigawa, #5612):
//
//	"If any source would deal 1 or more damage to a permanent or player
//	 this turn, it deals 2 damage to that permanent or player instead.
//	 Draw a card."
//
// A turn-long replacement that outlives the spell, so it is a scoped
// record (game.SetDamageForEffect, ModSetDamage): any source, any
// permanent or player, combat and noncombat damage alike, and the amount
// becomes 2 whatever it was — 3 becomes 2, 1 becomes 2. A source that
// would deal 0 damage deals none (CR 120.8), so there is nothing to
// replace. It is not a prevention effect, so "damage can't be prevented"
// leaves it alone. Beside another damage modifier the affected player or
// the affected permanent's controller orders them (CR 616.1); two Equal
// Treatments commute. Then the caster draws a card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "beef71f4-f607-4718-9fde-98e8d7871ce9",
		Name:         "Equal Treatment",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			ctx.Game.SetDamageForEffect(game.DamageSetting{
				EffectSource: ctx.Source(),
				Controller:   ctx.Controller(),
				Amount:       2,
				Recipients:   game.DamageRecipientsAny,
				Label:        "Equal Treatment",
			})
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
	})
}

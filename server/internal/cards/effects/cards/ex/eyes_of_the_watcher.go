package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Eyes of the Watcher — Enchantment {2}{U} (Fifth Dawn, #5604):
//
//	"Whenever you cast an instant or sorcery spell, you may pay {1}. If you
//	 do, scry 2."
//
// The payment is the keyed may-pay (Mind's Eye's shape): the scry happens
// only when the {1} was really paid, and the scry is declared on the spec.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "350b3c1c-b37e-4279-9b49-0fb93c5e7e33",
		Name:         "Eyes of the Watcher",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 2},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Or(effects.Instant(), effects.Sorcery()),
				"Eyes of the Watcher — you may pay {1}; if you do, scry 2",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{1}",
						Question: "Eyes of the Watcher — pay {1} to scry 2?",
						Then:     eyesOfTheWatcherScry,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var eyesOfTheWatcherScry = effects.PayUnlessBranches("pay-unless/eyes-of-the-watcher-scry-2",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.Scry{Player: ctx.Controller(), N: 2}.Apply(ctx)
	}, nil)

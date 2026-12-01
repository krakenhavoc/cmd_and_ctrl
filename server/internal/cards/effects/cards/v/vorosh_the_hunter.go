package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vorosh, the Hunter — Legendary Creature — Dragon {3}{B}{G}{U}, 6/6
// (Commander 2011, S82 OLD gap batch c019, #5574):
//
//	"Flying
//	 Whenever Vorosh deals combat damage to a player, you may pay {2}{G}. If
//	 you do, put six +1/+1 counters on Vorosh."
//
// Rith, the Awakener's pay-on-damage trigger: the payment is asked as the
// ability resolves (CR 603.5, MayPay) and the counters are its paid branch,
// put on Vorosh only if it is still the object that triggered (CR 400.7).
//
// No simplification.
func init() {
	const name = "Vorosh, the Hunter"
	effects.Register(effects.Spec{
		OracleID:        "fda3c312-1a76-425c-8b23-0196452c4a5e",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer,
				name+" — you may pay {2}{G}; if you do, put six +1/+1 counters on it",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{2}{G}",
						Question: name + " — pay {2}{G}?",
						Then:     voroshPaid,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var voroshPaid = effects.PayUnlessBranches("pay-unless/vorosh-the-hunter-counters",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		if !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
			return nil
		}
		return effects.CounterOnThis{Kind: game.CounterPlusOne, N: 6}.Apply(ctx)
	}, nil)

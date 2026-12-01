package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Numot, the Devastator — Legendary Creature — Dragon {3}{U}{R}{W}, 6/6
// (Commander 2011, #5574):
//
//	"Flying
//	 Whenever Numot deals combat damage to a player, you may pay {2}{R}. If
//	 you do, destroy up to two target lands."
//
// Crosis, the Purger's trigger with Ruthless Sniper's targets: zero, one or
// two target lands (anyone's, Numot's controller's included) are chosen as
// the trigger goes on the stack, and the {2}{R} is asked as it resolves.
// Paid, every target land still legal is destroyed in one event; one that
// left in response is skipped (CR 608.2b). Declined, nothing happens.
//
// No simplification.
func init() {
	t := effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer,
		"Numot — you may pay {2}{R}; if you do, destroy up to two target lands",
		func(g *game.Game, item *game.StackItem) error {
			return effects.MayPay{
				Chooser:  item.Controller,
				Cost:     "{2}{R}",
				Question: "Numot, the Devastator — pay {2}{R} to destroy up to two target lands?",
				Then:     numotPaid,
			}.Apply(effects.NewContext(g, item))
		})
	t.Targets = effects.TargetPermanent("up to two target lands", effects.Land()).WithCount(0, 2)
	effects.Register(effects.Spec{
		OracleID:        "1c6d4322-1588-4fc2-a60a-5b5e724638c5",
		Name:            "Numot, the Devastator",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{t},
	})
}

// numotPaid destroys every still-legal target land. An on-disk key: never
// renamed, never reused.
var numotPaid = effects.PayUnlessBranches("pay-unless/numot-the-devastator-destroy-lands",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.DestroyEachLegalTarget(nil, ctx)
	}, nil)

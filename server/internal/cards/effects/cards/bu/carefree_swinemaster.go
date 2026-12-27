package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Carefree Swinemaster — {2}{G} Creature — Gnome Ranger 1/4
//
//	"Whenever this creature attacks, you may pay {1}{G}. If you do, create a
//	 2/2 green Boar creature token that's tapped and attacking."
//
// The controller chooses what the Boar attacks, and it was never declared as
// an attacker (CR 508.4).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "411cf990-972c-4ee3-9ae4-98602f269407",
		Name:         "Carefree Swinemaster",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Carefree Swinemaster — you may pay {1}{G}; if you do, create a 2/2 green Boar token that's tapped and attacking",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{1}{G}",
						Question: "Carefree Swinemaster — pay {1}{G} to create a 2/2 green Boar token tapped and attacking?",
						Then:     carefreeSwinemasterPaid,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// carefreeSwinemasterPaid is "if you do, create a 2/2 green Boar creature
// token that's tapped and attacking". An on-disk key: never renamed, never
// reused.
var carefreeSwinemasterPaid = effects.PayUnlessBranches("pay-unless/carefree-swinemaster-boar",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.TappedAttackingTokensOfYourChoice(ctx, "Carefree Swinemaster", effects.TokenCard("2/2 green Boar"), 1)
	}, nil)

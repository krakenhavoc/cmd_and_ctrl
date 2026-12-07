package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shedding Snake — Creature — Snake {4}{B}, 6/5 (Unknown Event playtest):
//
//	"Menace
//	 When Shedding Snake enters the battlefield, you may pay 2 life. If you do, the commander tax on each of your commanders is
//	 reduced back to zero."
//
// The payment is the keyed "you may" (CR 119.4: a player with less than 2 life, or one who can't lose life, can't pay);
// the tax is each commander's count of previous casts from the command zone (CR 903.8), cleared by
// game.ResetCommanderTaxForEffect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "10debff6-facb-4bbb-b183-a6e7208d7141",
		Name:            "Shedding Snake",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Shedding Snake — you may pay 2 life; if you do, the commander tax on each of your commanders is reduced back to zero",
				func(g *game.Game, item *game.StackItem) error {
					p := g.PlayerByIDForEffect(item.Controller)
					if p == nil || !g.CanPayLifeLocked(p, 2) {
						return nil
					}
					return effects.MayChoice{
						Question: "Shedding Snake — pay 2 life to reduce the commander tax on each of your commanders to zero?",
						YesLabel: "Pay 2 life",
						NoLabel:  "Decline",
						LifeCost: 2,
						Then:     sheddingSnakePaid,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// sheddingSnakePaid is the "yes": pay 2 life, and only if that was paid, reset the tax. An on-disk key.
var sheddingSnakePaid = effects.MayYes("confirm/shedding-snake-pay-life-reset-commander-tax", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
	if p == nil || !ctx.Game.CanPayLifeLocked(p, 2) {
		return nil
	}
	if err := ctx.Game.PayLifeForEffect(ctx.Source(), ctx.Controller(), 2); err != nil {
		return nil
	}
	ctx.Game.ResetCommanderTaxForEffect(ctx.Controller())
	return nil
})

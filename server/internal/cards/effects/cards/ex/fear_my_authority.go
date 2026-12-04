package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fear My Authority — Ongoing Scheme (Duskmourn Commander, GAP7 batch f215,
// seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Creatures you control get +2/+2 and have fear. (They can't be blocked
//	 except by artifact creatures and/or black creatures.)
//	 At the beginning of your upkeep, abandon this scheme unless you discard
//	 a card or pay 3 life."
//
// A face-up scheme's statics function from the command zone (CR 314.4), so
// the anthem and the fear grant are the ordinary lord statics over the
// archenemy's creatures. The upkeep trigger is an upkeep pay-unless with an
// either payment (discard a card, or pay 3 life; a branch that can't be paid
// is not offered, CR 118.3); the decline abandons the scheme (CR 701.33).
//
// No simplification.
func init() {
	yours := effects.TribeFilter{YoursOnly: true}
	effects.Register(effects.Spec{
		OracleID:     "b52a46d6-2f5e-4e4e-9382-83264cc8e439",
		Name:         "Fear My Authority",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(yours, 2, 2),
			effects.TribalKeywordGrant(yours, "fear"),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Fear My Authority — abandon this scheme unless you discard a card or pay 3 life",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.ThisSchemeIsFaceUp(g, item) {
						return nil
					}
					pay := effects.EitherPayment(effects.DiscardPayment(1), effects.LifePayment(3))
					return effects.UpkeepPayUnless{
						Chooser:  item.Controller,
						Cost:     pay.Words,
						Action:   pay.Action,
						Question: "Fear My Authority — discard a card or pay 3 life, or abandon this scheme",
						Else:     fearMyAuthorityAbandon,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// fearMyAuthorityAbandon is the decline: abandon this scheme. An on-disk
// key: never renamed, never reused.
var fearMyAuthorityAbandon = effects.PayUnlessBranches("pay-unless/fear-my-authority-abandon", nil,
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		ctx.Game.AbandonSchemeForEffect(ctx.Source())
		return nil
	})

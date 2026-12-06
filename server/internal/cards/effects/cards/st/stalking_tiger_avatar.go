package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stalking Tiger Avatar — Vanguard (MTGO Vanguard, hand +0, life +2):
//
//	"Whenever you cast a creature spell, you may pay {1}. If you do, draw a
//	 card."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232), for each creature spell its owner casts. The payment is asked as
// the ability resolves (CR 603.5, MayPay) and "if you do" is its paid branch;
// a payment its owner can't fund is a decline. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a22d88eb-4d2f-4515-91d4-6195723c57a2",
		Name:         "Stalking Tiger Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Creature(), "Stalking Tiger Avatar — you may pay {1}; if you do, draw a card",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{1}",
						Question: "Stalking Tiger Avatar — pay {1} to draw a card?",
						Then:     stalkingTigerAvatarPaid,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// stalkingTigerAvatarPaid is the paid branch. An on-disk key: never renamed,
// never reused.
var stalkingTigerAvatarPaid = effects.PayUnlessBranches("pay-unless/stalking-tiger-avatar-draw",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.DrawCards{N: 1}.Apply(ctx)
	}, nil)

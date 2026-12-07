package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Starke — Vanguard (Vanguard, hand +0, life -2):
//
//	"At the beginning of your draw step, you may draw an additional card. If you do, put a card from your hand on the bottom of your library."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232). A draw-step trigger (Rites of Flourishing's shape) with a keyed "you may": the draw is the choice, and the card goes to the bottom only after drawing (Riddlesmith's linked clause). The bottom pick is Seek New Knowledge's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0c668c8f-4eaf-46d1-97d5-3b91040ef9bd",
		Name:         "Starke",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginDrawStep, effects.ByYou,
				"Starke — you may draw an additional card; if you do, put a card from your hand on the bottom of your library",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "Starke — draw an additional card, then put a card from your hand on the bottom of your library?",
						Draws:    1,
						YesLabel: "Draw",
						NoLabel:  "Decline",
						Then:     starkeAnswer,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// starkeAnswer is the "yes": draw a card, then put a card from the hand on
// the bottom of the library. An on-disk key.
var starkeAnswer = effects.MayYes("confirm/starke-vanguard-draw-and-bottom", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	if err := ctx.Game.DrawNForEffect(ctx.Controller(), 1); err != nil {
		return err
	}
	return effects.RfPutCardFromHandOnBottom(ctx, "Starke — put a card from your hand on the bottom of your library")
})

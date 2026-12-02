package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Azorius Aethermage — Creature — Human Wizard {1}{W}{U}, 1/1 (Dissension, S82
// OLD gap d070, #5598):
//
//	"Whenever a permanent is returned to your hand, you may pay {1}. If you do,
//	 draw a card."
//
// A permanent moving from the battlefield to a hand whose owner is the
// Aethermage's controller (CR 400.3: a card goes to its owner's hand; Warped
// Devotion's condition). The payment is Symmetry Matrix's MayPay.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "12971527-aa8e-4517-9b00-71474caebfd0",
		Name:         "Azorius Aethermage",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventZoneMove, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !effects.S82OldB615PermanentReturnedToAHand(ev, source, game.Characteristic{}, g) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && source != nil && c.Owner == source.Controller
			}, "Azorius Aethermage — you may pay {1}. If you do, draw a card",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{1}",
						Question: "Azorius Aethermage — pay {1} to draw a card?",
						Then:     effects.MayPayDrawACard,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

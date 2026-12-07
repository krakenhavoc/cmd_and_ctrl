package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spy Eye — Creature — Eye Spy {2}{U}{U}, 1/3 (Unstable, S82 seam S8-10,
// #6479):
//
//	"Flying
//	 Whenever this creature deals combat damage to a player, you may draw a
//	 card from that player's library."
//
// Flying is printed. The trigger is an optional draw (CR 603.5, OptionalDraw:
// a player who can't draw isn't offered it, CR 121.3); the draw is the
// controller's own draw in every respect (CR 121.1), and its card is the top
// card of the damaged player's library (seam S8-10), which stays that
// player's card in the controller's hand.
//
// No simplification.
const spyEyeName = "Spy Eye"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "0b4b9a83-e1bc-446b-9293-0618bb2696cf",
		Name:         spyEyeName,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OptionalDraw(effects.WheneverThisDealsCombatDamageToAPlayer(spyEyeName+" — you may draw a card from that player's library",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					return effects.DrawACardFromLibrary(effects.NewContext(g, item), item.Controller, item.Trigger.Event.Target, game.DrawThen{})
				}), spyEyeName+" — draw a card from that player's library?", 1),
		},
	})
}

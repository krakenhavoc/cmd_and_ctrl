package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sly Spy — Creature — Human Spy {2}{B}, 2/2 (Unstable, S82 gap7 f169, #6479):
//
//	"Whenever this creature deals combat damage to a player, that player reveals
//	 their hand. You choose a card from it with the longest name. That player
//	 discards that card."
//
// The hand is revealed to everyone (the printed "reveals"); you choose among the
// cards whose name is as long as any in that hand, the name measured in
// characters with the spaces and punctuation counted, and when several tie you
// pick any of them. The discard is the revealed-hand discard (CR 701.8), so
// madness and discard triggers see it.
//
// No simplification.
func init() {
	const name = "Sly Spy"
	effects.Register(effects.Spec{
		OracleID:     "aea37cab-79c7-44c9-b2fa-f505df267425",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer,
				name+" — that player reveals their hand; you choose a card from it with the longest name and they discard it",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					return effects.ChooseFromRevealedHand{
						Player: item.Trigger.Event.Target,
						Filter: effects.F169HasTheLongestNameInItsOwnersHand(),
						Label:  "card with the longest name",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

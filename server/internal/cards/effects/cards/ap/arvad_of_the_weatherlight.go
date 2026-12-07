package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Arvad of the Weatherlight — Legendary Creature — Human Knight {2}{W}{B}, 3/4 (Unknown Event playtest, S8-14 #6479):
//
//	"Rulebreaker — If Arvad of the Weatherlight is your Commander, you may include legendary permanents of any color
//	 in your deck regardless of color identity.
//	 Whenever Arvad deals combat damage to an opponent, you may put a legendary permanent card from your hand onto
//	 the battlefield."
//
// The Rulebreaker line is a deck-construction rule (CR 903.3a), read off the
// oracle text by the lobby's deck checker (internal/deck,
// commander_deck_rules.go); in the game it does nothing. The trigger is the
// combat-damage-to-an-opponent shape, and the put is the shared hand put
// (effects.PutFromHandOntoBattlefield), which offers only permanent cards; "you
// may" is the prompt's floor of zero.
//
// No simplification.
func init() {
	const label = "Arvad — you may put a legendary permanent card from your hand onto the battlefield"
	effects.Register(effects.Spec{
		OracleID:     "a98df6bd-e806-4ee1-a418-ad318d5d0425",
		Name:         "Arvad of the Weatherlight",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAnOpponent, label,
				func(g *game.Game, item *game.StackItem) error {
					return effects.PutFromHandOntoBattlefield{
						Player:   item.Controller,
						Match:    effects.Legendary(),
						Optional: true,
						Label:    label,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shimian Specter — Creature — Specter {2}{B}{B}, 2/2 (Magic 2013, S82 OLD gap
// batch c017, #5568):
//
//	"Flying
//	 Whenever this creature deals combat damage to a player, that player
//	 reveals their hand. You choose a nonland card from it. Search that
//	 player's graveyard, hand, and library for all cards with the same name
//	 as that card and exile them. Then that player shuffles."
//
// Ghastlord of Fugue's reveal of the damaged player's hand, with the choice
// limited to a nonland card and left in the hand (Pick the Brain's choose,
// with Keep rather than Pick the Brain's exile), then the extraction search for "all cards" (the chosen
// card included, since it is still in the hand), shuffled. A hand with no
// nonland card chooses nothing, so there is no name and no search.
//
// No simplification.
func init() {
	const name = "Shimian Specter"
	effects.Register(effects.Spec{
		OracleID:        "f20f0bf4-c74b-4df7-a849-270c35f5d99e",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer,
				name+" — that player reveals their hand; you choose a nonland card and exile every card with its name from their graveyard, hand and library",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					return effects.ChooseFromRevealedHand{
						Player: item.Trigger.Event.Target,
						Filter: effects.Nonland(),
						Label:  "nonland card",
						Keep:   true,
						Then:   shimianSpecterSearch,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var shimianSpecterSearch = effects.RevealedPickThen("revealed-pick/shimian-specter-search",
	func(ctx *effects.Context, pick game.RevealedPick) error {
		if len(pick.Chosen) == 0 {
			return nil
		}
		return effects.ExtractionSearch(ctx, "Shimian Specter", pick.FromPlayer, effects.ExtractionNames(pick.Chosen[0]), true)
	})

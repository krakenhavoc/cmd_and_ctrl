package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Fate Is Thrice Sealed — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f222, seam S7-19, #6479):
//
//	"When you set this scheme in motion, reveal the top three cards of your
//	 library. Put all land cards revealed this way onto the battlefield and the
//	 rest into your hand."
//
// Animist's Awakening's reveal with no choice: the lands enter together
// (untapped), then every other revealed card still in the library goes to the
// hand (F222RevealedRestToHand).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ab39e291-a020-431b-b518-b6274acd14d5",
		Name:         "Your Fate Is Thrice Sealed",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Your Fate Is Thrice Sealed — reveal the top three cards; lands onto the battlefield, the rest into your hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					revealed := g.RevealTopOfLibraryForEffect(item.Controller, ctx.Source(), 3,
						"Your Fate Is Thrice Sealed — revealed from the top of the library")
					return effects.PutFromLibraryOntoBattlefield{
						Player:   item.Controller,
						Cards:    revealed,
						Match:    effects.Land(),
						All:      true,
						ThenTail: effects.F222RevealedRestToHand,
					}.Apply(ctx)
				}),
		},
	})
}

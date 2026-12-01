package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grave Scrabbler — Creature — Zombie {3}{B} 2/2 (Commander 2019, S82 older-set gap c007, #5517):
//
//	"Madness {1}{B}
//	 When this creature enters, if its madness cost was paid, you may return
//	 target creature card from a graveyard to its owner's hand."
//
// Madness is the engine's keyword (CR 702.35). "If its madness cost was paid" is an
// intervening "if" (CR 603.4) over the permanent's cast provenance (CR 400.7d), as
// Latchkey Faerie reads prowl: a hard-cast Scrabbler, or one put onto the
// battlefield without being cast, returns nothing. The target is any graveyard's
// creature card and the card goes to its owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b1afaf1c-2311-4fdc-b78c-98bf1892d1de",
		Name:         "Grave Scrabbler",
		Completeness: effects.CompletenessFull,
		Madness:      "{1}{B}",
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(
				effects.On(game.EventETB, effects.AllOf(effects.Self, func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return source != nil && source.Provenance.AltCost == game.AltCostKeyMadness
				}), "Grave Scrabbler — return target creature card from a graveyard to its owner's hand",
					func(g *game.Game, item *game.StackItem) error {
						return effects.ReturnFirstLegalGraveyardTarget(g, item, game.ZoneHand)
					}),
				effects.TargetCardInGraveyard("target creature card in a graveyard", effects.Creature())),
				"Grave Scrabbler — return a creature card?"),
		},
	})
}

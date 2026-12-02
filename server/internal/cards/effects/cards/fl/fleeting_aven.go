package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fleeting Aven — Creature — Bird Wizard {1}{U}{U}, 2/2 (Onslaught):
//
//	"Flying
//	 Whenever a player cycles a card, return this creature to its owner's
//	 hand."
//
// Any player's cycling triggers it (CR 702.29), unlike "whenever you
// cycle"; the bounce is of this object only (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7215b1d9-eb8b-41bc-a7e2-1930d9cd5365",
		Name:            "Fleeting Aven",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCycle, effects.AnyPlayer, "Fleeting Aven — return it to its owner's hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.BounceToHand{Target: ctx.Source()}.Apply(ctx)
				}),
		},
	})
}

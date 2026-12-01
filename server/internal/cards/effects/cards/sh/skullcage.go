package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skullcage — Artifact {4} (Archenemy, S82 OLD gap batch c020, #5580):
//
//	"At the beginning of each opponent's upkeep, this artifact deals 2 damage to
//	 that player unless they have exactly three or exactly four cards in hand."
//
// Misers' Cage's trigger over every opponent's upkeep, but the hand is read
// as it resolves and not as it triggers: "unless" is not an intervening "if"
// (CR 603.4), so the ability goes on the stack whatever the hand holds and the
// damage is skipped only if that player has exactly three or four cards then.
// The damage is dealt by the Skullcage, as it last existed if it has left.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a96387fb-ff10-4299-8f42-aa61da693d07",
		Name:         "Skullcage",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, effects.ByAnOpponent,
				"Skullcage — 2 damage to that player unless they have exactly three or exactly four cards in hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					player := ctx.Trigger().Event.Actor
					if n := effects.CardsInHand(g, player); n == 3 || n == 4 {
						return nil
					}
					return effects.DealDamage{Source: item.SourceCardID, Target: player, Amount: 2}.Apply(ctx)
				}),
		},
	})
}

package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lavaborn Muse — Creature — Spirit {3}{R}, 3/3 (Legions, S82 OLD gap batch
// d034, #5609):
//
//	"At the beginning of each opponent's upkeep, if that player has two or fewer
//	 cards in hand, this creature deals 3 damage to that player."
//
// An intervening "if" (CR 603.4): the trigger is asked on the opponent's upkeep
// and the hand is counted again as it resolves, so a player who has drawn out of
// it in response takes nothing.
//
// No simplification.
func init() {
	const label = "Lavaborn Muse — deals 3 damage to that player"
	holds := effects.OldD034UpkeepPlayerHasAtMostCards(2)
	effects.Register(effects.Spec{
		OracleID:     "2825ff5a-5340-4494-bfde-80f6f5bce5a2",
		Name:         "Lavaborn Muse",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
				return effects.ByAnOpponent(ev, source, ch, g) && effects.CardsInHand(g, ev.Actor) <= 2
			}, label, func(g *game.Game, item *game.StackItem) error {
				player, ok := holds(g, item)
				if !ok {
					return nil
				}
				return effects.DealDamage{Source: item.SourceCardID, Target: player, Amount: 3}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

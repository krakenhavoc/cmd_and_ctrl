package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Cheese Stands Alone — Enchantment {4}{W}{W} (Unglued, gap7 f048,
// #6479):
//
//	"When you control no permanents other than The Cheese Stands Alone and
//	 have no cards in hand, you win the game."
//
// A state trigger (CR 603.8): it triggers whenever you control nothing but
// this enchantment and your hand is empty, once while it waits or is on the
// stack. The win is checked as it resolves only by the trigger itself, so a
// card drawn in response does not stop it (it is not an intervening "if").
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f38b9fbc-1cb9-450a-93e8-a6b8139956ae",
		Name:         "The Cheese Stands Alone",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenState("The Cheese Stands Alone — you win the game",
				func(g *game.Game, source *game.Card, controller uuid.UUID) bool {
					p := g.PlayerByIDForEffect(controller)
					if p == nil || p.Eliminated || p.Hand.Size() != 0 {
						return false
					}
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == controller && c.InstanceID != source.InstanceID {
							return false
						}
					}
					return true
				},
				func(g *game.Game, item *game.StackItem) error {
					return effects.WinTheGame{Player: item.Controller}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

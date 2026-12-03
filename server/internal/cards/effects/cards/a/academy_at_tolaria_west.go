package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Academy at Tolaria West — Plane — Dominaria (Planechase Anthology, S82 gap7, #6479):
//
//	"At the beginning of your end step, if you have no cards in hand, draw
//	 seven cards.
//	 Whenever chaos ensues, discard your hand."
//
// A plane (ADR 0216 §6). The end-step ability is on the planar controller's end
// step (CR 901.6) behind an intervening "if" on their empty hand, checked as it
// triggers and again as it resolves (CR 603.4). The chaos ability (CR 311.7)
// discards the planar controller's whole hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "15b979de-c8ee-4664-9ca7-6c4eb3346967",
		Name:         "Academy at Tolaria West",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondGapB09YouHaveNoCardsInHand{},
				effects.On(game.EventBeginEndStep, effects.ByYou, "Academy at Tolaria West — if you have no cards in hand, draw seven cards",
					func(g *game.Game, item *game.StackItem) error {
						return effects.DrawCards{Player: item.Controller, N: 7}.Apply(effects.NewContext(g, item))
					})),
			effects.WheneverChaosEnsues("Academy at Tolaria West — discard your hand",
				func(g *game.Game, item *game.StackItem) error {
					_, err := effects.DiscardWholeHand(g, item.Controller)
					return err
				}),
		},
	})
}

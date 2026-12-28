package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hoverguard Sweepers — Creature — Drone {6}{U}{U}, 5/6 (Commander 2014, S82
// gap batch c013, #5553):
//
//	"Flying
//	 When this creature enters, you may return up to two target creatures to
//	 their owners' hands."
//
// Flying rides PrintedKeywords. The targets are chosen as the trigger goes on
// the stack (up to two, so none is allowed, which is the "may"); the ones still
// legal return together when it resolves and one that left is skipped (CR
// 608.2b), Waterwhirl's bounce.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "853ef032-a2f7-4e6b-a210-03e96855d062",
		Name:            "Hoverguard Sweepers",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.WhenThisEnters("Hoverguard Sweepers — you may return up to two target creatures to their owners' hands", func(g *game.Game, item *game.StackItem) error {
					g.BounceCardsToHandForEffect(effects.LegalTargetCardIDs(effects.NewContext(g, item)))
					return nil
				}),
				effects.TargetCreature("up to two target creatures").WithCount(0, 2)), game.Purpose{RemovesByBounce: true}),
		},
	})
}

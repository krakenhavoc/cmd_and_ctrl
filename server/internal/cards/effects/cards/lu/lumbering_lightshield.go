package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lumbering Lightshield — Creature — Illusion {1}{W}, 1/4 (Alchemy: Jumpstart
// 2021, S82 GAP7 f203, #6479):
//
//	"When Lumbering Lightshield enters, target opponent reveals a nonland card
//	 at random from their hand. It perpetually gains "This spell costs {1} more
//	 to cast.""
//
// The card is chosen by the keyed pick stream among the nonland cards of the
// opponent's hand, revealed to the table, and gains S7-04's perpetual cost
// increase. A target that is illegal as the trigger resolves does nothing
// (CR 608.2b); a hand with no nonland card reveals nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5230d0fc-2688-495d-9fd0-0d71ac27c811",
		Name:         "Lumbering Lightshield",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Lumbering Lightshield — target opponent reveals a nonland card at random from their hand; it perpetually gains \"This spell costs {1} more to cast.\"",
					effects.Do(effects.Instruction(func(ctx *effects.Context) error {
						opp, ok := effects.FirstLegalPlayerTarget(ctx)
						if !ok {
							return nil
						}
						id := effects.RevealRandomNonlandFromHand(ctx, opp)
						return effects.PerpetuallyModifyCard(ctx, id, game.PerpetualCostMoreMod(1))
					}))),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}

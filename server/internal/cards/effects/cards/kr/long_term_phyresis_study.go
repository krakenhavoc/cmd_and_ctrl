package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Long-Term Phyresis Study — Enchantment {2}{B} (Unknown Event playtest, gap7 f179,
// #6479):
//
//	"Poison Tolerance +1 (It takes an additional poison counter for you to lose the
//	 game to poison.)
//	 When Long-Term Phyresis Study enters the battlefield, return up to one target
//	 creature card from your graveyard to your hand. Then, draw a card."
//
// Poison Tolerance is Spec.PoisonTolerance (Naturalize the Phyresis); the enters
// trigger is Baloth Null's up-to-N return with a draw after it. The draw happens
// even when no card was chosen (CR 608.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c67eebac-13b0-47d3-a421-0ac1823771aa",
		Name:            "Long-Term Phyresis Study",
		Completeness:    effects.CompletenessFull,
		PoisonTolerance: 1,
		Purpose:         game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Long-Term Phyresis Study — return up to one target creature card from your graveyard to your hand, then draw a card",
					effects.Do(effects.Instruction(effects.ReturnLegalGraveyardTargetsToHand), effects.DrawCards{N: 1})),
				effects.TargetCardInGraveyard("up to one target creature card from your graveyard", effects.YouOwn(), effects.Creature()).WithCount(0, 1)),
		},
	})
}

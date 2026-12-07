package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Occupation of Llanowar — Battle — Control Point {1}{G}, defense 4
// (Unknown Event playtest, GAP9 seam S9-18, #6479):
//
//	"(Any opponent may attack this battle. When an opponent defeats this,
//	 exile it, then put it onto the battlefield under that player's
//	 control with 4 defense counters. This is different from sieges!)
//	 At the beginning of your combat step, put a +1/+1 counter on target
//	 creature you control."
//
// A Control Point chooses no protector, so its controller defends it and
// every opponent may attack it (game.IsControlPoint, CR 310.9a-b). The
// defeat trigger is WhenAnOpponentDefeatsThisControlPoint with four
// defense counters. "Your combat step" is the beginning of combat on its
// controller's turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e504070d-f38d-4240-b602-6d4e38c9155a",
		Name:         "Occupation of Llanowar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtBeginningOfYourCombat("Occupation of Llanowar — put a +1/+1 counter on target creature you control",
				effects.PlusOneCounterOnChosenTarget),
				effects.TargetCreature("target creature you control", effects.YouControl())),
			effects.WhenAnOpponentDefeatsThisControlPoint("Occupation of Llanowar — exile it, then put it onto the battlefield under the defeater's control with 4 defense counters", 4),
		},
	})
}

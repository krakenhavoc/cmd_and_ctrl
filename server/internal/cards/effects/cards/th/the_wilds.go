package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Wilds — Plane — Eldraine (March of the Machine Commander, S82 gap7
// f004, #6479):
//
//	"When you planeswalk to The Wilds and at the beginning of your upkeep,
//	 create a Food token.
//	 Whenever chaos ensues, target player sacrifices a creature of their
//	 choice. If they do, you create a Food token. You create two Food tokens
//	 instead if the sacrificed creature's toughness was 4 or greater."
//
// A plane (ADR 0216 §6). The first ability is one trigger with two
// conditions. The chaos ability (CR 311.7) targets any player; the Food
// waits for the sacrifice and reads the sacrificed creature's toughness as
// it last existed on the battlefield (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cb7ae16a-9982-4782-9e20-07bb771d0601",
		Name:         "The Wilds",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("The Wilds — create a Food token", effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
			effects.Targeting(effects.WheneverChaosEnsues("The Wilds — target player sacrifices a creature; if they do, you create a Food token, two if its toughness was 4 or greater",
				effects.F004WildsChaos),
				effects.TargetPlayer("target player")),
		},
	})
}

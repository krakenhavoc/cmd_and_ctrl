package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glowering Rogon — Creature — Beast {5}{G}, 4/4 (Legions, S82 OLD gap batch
// d033, #5609):
//
//	"Amplify 1 (As this creature enters, put a +1/+1 counter on it for each
//	 Beast card you reveal in your hand.)"
//
// Amplify 1 (CR 702.38a) over Beast cards.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e9ed7322-53d4-419a-809f-78824aeaf99e",
		Name:         "Glowering Rogon",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Amplify("Glowering Rogon", 1, "Beast")},
	})
}

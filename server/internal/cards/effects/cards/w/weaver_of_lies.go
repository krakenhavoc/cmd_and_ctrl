package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Weaver of Lies — Creature — Beast {5}{U}{U}, 4/4 (Legions, #5609):
//
//	"Morph {4}{U}
//	 When this creature is turned face up, turn any number of target creatures
//	 with morph abilities other than this creature face down."
//
// Backslide's clause (a creature with a morph ability, which a face-down
// permanent is not, CR 708.2a) with any number of targets and the Weaver itself
// excluded. Each target still legal as the trigger resolves is turned over
// (CR 708.2a); a creature that can't be, like a double-faced one, is skipped
// (CR 708.2b, CR 712.16). Zero targets is legal.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "bb2fca84-fc19-4c04-b146-1059aa975535",
		Name:             "Weaver of Lies",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{4}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisIsTurnedFaceUp("Weaver of Lies — turn any number of target creatures with morph abilities other than this creature face down",
				effects.OldD038TurnTargetsFaceDown),
				effects.Another(effects.TargetCreature("any number of target creatures with morph abilities other than this creature", effects.WithMorphAbility()).WithCount(0, 0))),
		},
	})
}

package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Very Soil Shall Shake — Ongoing Scheme (Archenemy: Nicol Bolas, GAP7
// batch f222, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Creatures you control get +2/+2 and have trample.
//	 When a creature you control dies, abandon this scheme."
//
// Fear My Authority's anthem (layer 7c and layer 6) over the archenemy's
// creatures, working from the face-up scheme (CR 314.4). The trigger watches
// each of their creatures dying; the first abandons the scheme and the rest,
// triggered together, abandon nothing (it is already face down).
//
// No simplification.
func init() {
	yours := effects.TribeFilter{YoursOnly: true}
	effects.Register(effects.Spec{
		OracleID:     "5fab8178-4265-4b04-9298-0e199da20a93",
		Name:         "The Very Soil Shall Shake",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(yours, 2, 2),
			effects.TribalKeywordGrant(yours, "trample"),
		},
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.WheneverACreatureYouControlDies("The Very Soil Shall Shake — abandon this scheme",
				func(g *game.Game, item *game.StackItem) error {
					effects.AbandonThisScheme(g, item)
					return nil
				})),
		},
	})
}

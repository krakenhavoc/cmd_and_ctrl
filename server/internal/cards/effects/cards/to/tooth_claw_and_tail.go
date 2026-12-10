package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tooth, Claw, and Tail — Scheme (Archenemy: Nicol Bolas, GAP7 batch f222,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, destroy up to three target nonland
//	 permanents."
//
// Armaggon's destroy: zero to three targets of any controller, destroyed
// together in one event.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ceede28d-57f0-415a-a8cf-bc5d97203cd2",
		Name:         "Tooth, Claw, and Tail",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouSetThisSchemeInMotion("Tooth, Claw, and Tail — destroy up to three target nonland permanents",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DestroyEachLegalTarget(item, effects.NewContext(g, item))
				}),
				effects.TargetPermanent("up to three target nonland permanents", effects.Nonland()).WithCount(0, 3)),
		},
	})
}

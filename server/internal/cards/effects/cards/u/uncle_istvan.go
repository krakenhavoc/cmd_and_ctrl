package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Uncle Istvan — Creature — Human {1}{B}{B}{B}, 1/3 (The Dark, S82 OLD b861,
// #5638):
//
//	"Prevent all damage that would be dealt to this creature by creatures."
//
// A standing CR 615.1a prevention (Blessed Sanctuary's shape) narrowed to
// damage whose source is a creature as it would be dealt, combat or not.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "44e855a4-95f9-4515-a868-a8ad7a2db751",
		Name:         "Uncle Istvan",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.PreventAllDamageDealtTo(effects.PreventionStatic{
				To:    effects.ToThisCreature,
				From:  effects.FromACreature(),
				Label: "Uncle Istvan — prevent all damage that would be dealt to it by creatures",
			}),
		},
	})
}

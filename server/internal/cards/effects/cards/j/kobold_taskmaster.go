package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kobold Taskmaster — Creature — Kobold {1}{R}, 1/2 (Legends, S82 OLD batch 871):
//
//	"Other Kobold creatures you control get +1/+0."
//
// The shared tribal lord (layer 7c), restricted to your other Kobolds.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "372f2534-25dc-4ff3-9891-31ee42b33345",
		Name:         "Kobold Taskmaster",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Kobold"}, Others: true, YoursOnly: true}, 1, 0),
		},
	})
}

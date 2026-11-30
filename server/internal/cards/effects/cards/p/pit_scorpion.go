package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pit Scorpion — Creature — Scorpion {2}{B}, 1/1 (Legends, S82 OLD batch 867, #5639):
//
//	"Whenever this creature deals damage to a player, that player gets a
//	 poison counter."
//
// Any damage, combat or not (Sabertooth Cobra's first half). The player is
// the one damaged.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4804fc42-588c-487a-8ff7-bcc16749fc1f",
		Name:         "Pit Scorpion",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.OldB867WheneverThisDealsDamageToAPlayerPoison("Pit Scorpion")},
	})
}

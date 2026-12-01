package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Urza's Chalice — Artifact {1} (Antiquities, S82 OLD b886, #5640):
//
//	"Whenever a player casts an artifact spell, you may pay {1}. If you do, you gain 1 life."
//
// Any player's artifact spell, the Chalice's own controller's included. The {1} is the Chalice
// controller's, paid as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fde25440-1810-46ba-a112-b54091593b66",
		Name:         "Urza's Chalice",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldB886UrzasChaliceTrigger("Urza's Chalice — you may pay {1}; if you do, you gain 1 life"),
		},
	})
}

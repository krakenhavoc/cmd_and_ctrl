package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tunnel — Instant {R} (Limited Edition Alpha, S82 OLD batch 905, #5642):
//
//	"Destroy target Wall. It can't be regenerated."
//
// Terror's body on a Wall clause: the creature subtype is read through the
// layers, and "can't be regenerated" rides the destroy (CR 701.19c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "80559618-9dd9-4987-b3bc-1a1b5537bbc5",
		Name:         "Tunnel",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.OnlyTargets("Wall", effects.TargetCreature("target Wall", effects.HasSubtype("Wall"))),
		OnResolve:    effects.DestroyTheTargetPermanentNoRegen,
	})
}

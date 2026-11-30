package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Golgothian Sylex — Artifact {4} (Antiquities, S82 OLD batch 884, #5640):
//
//	"{1}, {T}: Each nontoken permanent with a name originally printed in the
//	 Antiquities expansion is sacrificed by its controller."
//
// The names are CR 206.3b's list, the way City in a Bottle reads the Arabian
// Nights names. Every nontoken permanent with one, whoever controls it and the
// Sylex itself included, is sacrificed by its own controller as the ability
// resolves; a token has no printed name (CR 111.4) and stays. Sacrificing is not
// destroying, so indestructible and regeneration don't help.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "95197f8f-c24e-4d13-a106-7186b3cc59e0",
		Name:         "Golgothian Sylex",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{1}, {T}: Each nontoken permanent with a name originally printed in the Antiquities expansion is sacrificed by its controller.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{
				Matches: game.SweepAllPermanents, How: game.SweepSacrifice, Partial: true,
			}},
			Cost:   effects.Plus(effects.ManaCost("{1}"), effects.TapCost()),
			Effect: effects.OldB884GolgothianSylex,
		}},
	})
}

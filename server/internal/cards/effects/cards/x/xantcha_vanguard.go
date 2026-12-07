package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Xantcha — Vanguard (Vanguard, hand +1, life +3):
//
//	"Sacrifice a permanent: Regenerate target creature."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a6ef1dd1-2b90-486d-a83b-5a0633b73395",
		Name:         "Xantcha",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice a permanent: Regenerate target creature.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.SacrificeAPermanent(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.RegenerateTheTargetPermanent,
		}},
	})
}

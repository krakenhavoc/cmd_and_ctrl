package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Scuttling Death — Creature — Spirit {4}{B}, 4/2 (Champions of Kamigawa, #5603):
//
//	"Sacrifice this creature: Target creature gets -1/-1 until end of turn.
//	 Soulshift 4"
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f9927216-edf2-4ef7-90eb-447b9e08f7b3",
		Name:         "Scuttling Death",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Soulshift(4, "Scuttling Death")},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Target creature gets -1/-1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet | game.AnswerRemove, Targets: game.ForTargets(effects.HarmUntilEOT(0, -1, -1))},
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.PumpAndGrantFirstTarget(-1, -1, "Scuttling Death — -1/-1"),
		}},
	})
}

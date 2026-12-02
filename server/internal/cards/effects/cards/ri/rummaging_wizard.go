package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rummaging Wizard — Creature — Human Wizard {3}{U}, 2/2 (Onslaught, S82, #5610):
//
//	"{2}{U}: Surveil 1."
//
// A mana-only activated row (no {T}) that surveils 1 (CR 701.25a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "99002f0c-762b-4714-afe3-5b011350aefd",
		Name:         "Rummaging Wizard",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{U}: Surveil 1.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{2}{U}"),
			Effect:  effects.Do(effects.Surveil{N: 1}),
		}},
	})
}

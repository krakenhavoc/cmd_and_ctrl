package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Foriysian Interceptor — Creature — Human Soldier {3}{W}, 0/5 (Time Spiral,
// S82 OLD gap batch d095, #5596):
//
//	"Flash
//	 Defender
//	 This creature can block an additional creature each combat."
//
// Foriysian Brigade's extra block (multi_block.go) with two printed keywords.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "52989a30-773d-4daf-aea3-8dbee2a947fa",
		Name:            "Foriysian Interceptor",
		Purpose:         game.Purpose{Answers: game.AnswerCombatGrant | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "defender"},
		Static:          []game.StaticAbility{effects.CanBlockAdditional(effects.SelfOnly, 1)},
	})
}

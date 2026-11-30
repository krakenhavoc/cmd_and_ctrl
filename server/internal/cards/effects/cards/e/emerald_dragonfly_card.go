package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Emerald Dragonfly — Creature — Insect {1}{G}, 1/1 (Legends, S82 OLD b865,
// #5639):
//
//	"Flying
//	 {G}{G}: This creature gains first strike until end of turn."
//
// Boreal Griffin's self-grant. (The file is named _card because a file name ending in
// _dragonfly is a GOOS build constraint and would never be compiled.)
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b067aa04-5977-4371-85d1-78d2884df03f",
		Name:            "Emerald Dragonfly",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}: This creature gains first strike until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant, Pump: &game.Pump{Keywords: []string{"first strike"}}},
			Cost:    effects.ManaCost("{G}{G}"),
			Effect:  effects.ThisGainsKeywordUntilEndOfTurn("first strike", "Emerald Dragonfly — first strike until end of turn"),
		}},
	})
}

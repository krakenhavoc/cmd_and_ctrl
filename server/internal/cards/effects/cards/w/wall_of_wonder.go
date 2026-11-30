package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wall of Wonder — Creature — Wall {2}{U}{U}, 1/5 (Legends, S82 OLD batch 871):
//
//	"Defender
//	 {2}{U}{U}: This creature gets +4/-4 until end of turn and can attack this
//	 turn as though it didn't have defender."
//
// Defender rides PrintedKeywords. The ability is one effect: the +4/-4 boost,
// then Mirror Wall's defender waiver (CR 702.3), both applied to the creature as
// the ability resolves. Activated twice it is 9/-3 and dies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "10889b44-d031-413c-a8c4-d6c13c400e01",
		Name:            "Wall of Wonder",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{U}{U}: This creature gets +4/-4 until end of turn and can attack this turn as though it didn't have defender.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.ManaCost("{2}{U}{U}"),
			Effect:  effects.OldB871WallOfWonder,
		}},
	})
}

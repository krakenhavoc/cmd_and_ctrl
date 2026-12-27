package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Thick-Skinned Goblin — Creature — Goblin Shaman {1}{R}, 2/1 (Time Spiral,
// #5596):
//
//	"You may pay {0} rather than pay the echo cost for permanents you
//	 control.
//	 {R}: This creature gains protection from red until end of turn."
//
// The waiver is read by the echo trigger as it resolves (EchoCostWaived,
// echo.go): while a permanent with this ability is under the echo
// permanent's controller's control, the payment asked is {0}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     effects.ThickSkinnedGoblinOracleID,
		Name:         "Thick-Skinned Goblin",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "You may pay {0} rather than pay the echo cost for permanents you control.",
			Layer:     game.Layer6Ability,
			AppliesTo: effects.SelfOnly,
			Apply:     func(*game.Characteristic, *game.Card, *game.Game, *game.Card) {},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}: This creature gains protection from red until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerProtect, SurvivesSourceOnly: true},
			Cost:    effects.ManaCost("{R}"),
			Effect:  effects.ThisGainsKeywordUntilEndOfTurn("protection from red", "Thick-Skinned Goblin — protection from red until end of turn"),
		}},
	})
}

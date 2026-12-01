package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Puppeteer — Creature — Human Wizard {2}{U} 1/2 (Eighth Edition, #5607):
//
//	"{U}, {T}: You may tap or untap target creature."
//
// Rimewind Taskmage's tap-or-untap body over a creature target: the choice is
// made as the ability resolves (and may be declined), and a target that has
// become illegal does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b6597ae6-ae32-4409-8ba9-1015b6ffe2d2",
		Name:         "Puppeteer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, {T}: You may tap or untap target creature.",
			Purpose: game.Purpose{Answers: game.AnswerRestrict},
			Cost:    effects.Plus(effects.ManaCost("{U}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.B38TapOrUntapTarget("Puppeteer"),
		}},
	})
}

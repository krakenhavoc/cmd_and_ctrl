package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riptide Director — Creature — Human Wizard {2}{U}{U}, 2/3 (Legions, S82 OLD gap
// batch d036, #5609):
//
//	"{2}{U}{U}, {T}: Draw a card for each Wizard you control."
//
// The Wizards are counted as the ability resolves, the Director itself among them
// while it is still on the battlefield (CR 608.2h); it has {T} in its cost, so
// summoning sickness applies (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f7ae67c7-9005-4806-8130-5895dcd9879a",
		Name:         "Riptide Director",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{U}{U}, {T}: Draw a card for each Wizard you control.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}{U}{U}"), effects.TapCost()),
			Effect:  effects.OldD036DrawAForEachWizardYouControl,
		}},
	})
}

package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wyll of the Fiend Pact — Legendary Creature — Human Warlock {3}{B}{R}{R}, 5/5
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f143, #6479), a specialized
// Wyll, Pact-Bound Duelist (S7-07):
//
//	"When this creature specializes, you may sacrifice another creature or an
//	 artifact. When you do, draw three cards unless target opponent pays 5
//	 life."
//
// "When you do" is a reflexive trigger (CR 603.12) that targets an opponent as it goes
// on the stack; that opponent may pay 5 life, and if they do not you draw three cards.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a65cb73e-d654-4975-8e6d-2842a0bae38d",
		Name:         "Wyll of the Fiend Pact",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Wyll of the Fiend Pact — you may sacrifice another creature or an artifact; when you do, draw three cards unless target opponent pays 5 life",
				effects.WyllMaySacrificeAnother("Wyll of the Fiend Pact — sacrifice another creature or an artifact? When you do, draw three cards unless target opponent pays 5 life", effects.WyllFiendSacrificed)),
		},
	})
}

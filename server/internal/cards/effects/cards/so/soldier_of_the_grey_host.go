package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soldier of the Grey Host — Creature — Spirit Soldier {3}{W}, 2/2 (The Hobbit):
//
//	"Flash
//	 Flying
//	 When this creature enters, target creature gets +2/+0 until end of
//	 turn."
//
// Any creature, the Soldier included, picked as the trigger goes on the
// stack (CR 603.3d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a04c6059-d9e2-4b2b-9db5-f936d69da4d4",
		Name:            "Soldier of the Grey Host",
		Purpose:         game.Purpose{Answers: game.AnswerPump | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Soldier of the Grey Host — target creature gets +2/+0 until end of turn",
				effects.BoostTargetUntilEOT("Soldier of the Grey Host — +2/+0", 2, 0)),
				effects.TargetCreature("target creature")),
		},
	})
}

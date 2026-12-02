package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mad Dog — Creature — Dog {1}{R}, 2/2 (Odyssey, S82 gap batch d016, #5613):
//
//	"At the beginning of your end step, if this creature didn't attack or come
//	 under your control this turn, sacrifice it."
//
// An intervening "if" (CR 603.4) read as the end step begins and again as the
// trigger resolves: the Dog attacked this turn (the attack tally), or entered or
// changed controllers this turn (the summoning-sickness stamp, which is cleared
// at its controller's untap step), and it is safe. A Dog that has left, or left
// and come back as a new object, is not sacrificed (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "097bce84-22b1-4d7b-b566-e7c23eb626b9",
		Name:         "Mad Dog",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldD016AtYourEndStepIfDidntAttackOrArrive("Mad Dog — sacrifice it (it didn't attack or come under your control this turn)"),
		},
	})
}

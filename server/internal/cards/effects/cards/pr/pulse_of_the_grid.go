package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pulse of the Grid — Instant {1}{U}{U} (Darksteel, S82 OLD gap batch d066,
// #5605):
//
//	"Draw two cards, then discard a card. Then if an opponent has more cards in
//	 hand than you, return Pulse of the Grid to its owner's hand."
//
// Two draws, then the controller's own discard prompt; the comparison runs once
// the discard has landed (OldD066PulseOfTheGridDone), while the spell's
// resolution is still parked behind that prompt, so the spell can still be sent
// to its owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "73ea32e4-72c5-42ee-8ed5-21dee83d7eec",
		Name:         "Pulse of the Grid",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2, Answers: game.AnswerValue},
		OnResolve:    effects.OldD066PulseOfTheGrid,
	})
}

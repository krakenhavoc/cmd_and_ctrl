package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gitaxian Probe — Sorcery {U/P} (EDHREC rank 523):
//
//	"({U/P} can be paid with either {U} or 2 life.)
//	 Look at target player's hand.
//	 Draw a card."
//
// A peek and a cantrip. The body is
// lookAtTargetPlayersHandThenDraw, shared with Peek: "look at" is not
// "reveal", so only the caster learns the hand, and the effect marks
// the caster as a knower of each card rather than calling
// RevealHandForEffect, which would show the hand to the whole table —
// information the printed card never gives the other two players.
//
// The Phyrexian symbol's "or 2 life" half is the ENGINE's since #787
// (a cast announcing CastSpellParams.PhyrexianLife: 1 pays 2 life
// through the cost path and owes no mana, CR 107.4f) and the BOARD's
// since #916 (the cast prompt offers "pay 1 with life"). So the free
// draw is really free of mana, which is the whole card.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1d67f5ff-1fce-45e5-b6a1-416c569351e2",
		Name:         "Gitaxian Probe",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerValue}, // #8571: as Peek, the caster's draw and nothing done to the player
		Targets:      effects.TargetPlayer("target player"),
		OnResolve:    effects.LookAtTargetPlayersHandThenDraw,
	})
}

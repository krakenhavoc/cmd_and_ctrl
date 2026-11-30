package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Backup Plan — Conspiracy (Conspiracy, #5557):
//
//	"(Start the game with this conspiracy face up in the command zone.)
//	 Draw an additional hand of seven cards as the game begins. Before taking
//	 mulligans, shuffle all but one of your hands into your library."
//
// CR 315.5a: a conspiracy's ability may affect the start-of-game procedure.
// As the hands are dealt its owner draws a second hand of seven after the
// first, and is asked which hand to keep (an option pick whose options carry
// each hand's cards); the others are shuffled into the library. No keep or
// mulligan is taken until every such question is answered (ADR 0227's
// 2026-11-30 amendment). Two Backup Plans draw two more hands.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6f14f61f-e533-4541-b861-4dbaf0d88833",
		Name:         "Backup Plan",
		Completeness: effects.CompletenessFull,
		Pregame:      &game.ConspiracyPregame{ExtraHands: 1},
	})
}

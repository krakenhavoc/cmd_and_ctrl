package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cranial Extraction — Sorcery — Arcane {3}{B} (Champions of Kamigawa, S82
// #5603):
//
//	"Choose a nonland card name. Search target player's graveyard, hand, and
//	 library for all cards with that name and exile them. Then that player
//	 shuffles."
//
// Slaughter Games' name search over any target player (CranialExtraction):
// the name is typed as the spell resolves, every matching nonland card in the
// player's graveyard, hand and library is exiled, and the player shuffles.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "33528049-6ef7-4ace-89e1-b83993492193",
		Name:         "Cranial Extraction",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve:    effects.CranialExtraction("Cranial Extraction"),
	})
}

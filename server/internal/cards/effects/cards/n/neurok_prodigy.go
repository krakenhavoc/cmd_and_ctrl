package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Neurok Prodigy — Creature — Human Wizard {2}{U}, 2/1 (Darksteel, S82 OLD gap
// batch d065, #5605):
//
//	"Flying
//	 Discard an artifact card: Return this creature to its owner's hand."
//
// Molten Vortex's discard-a-typed-card cost with Bramble Familiar's return of
// the source: a source that left and came back is a new object and stays.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "910860ce-d617-48c1-b44d-b1d95cdd006f",
		Name:            "Neurok Prodigy",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Discard an artifact card: Return this creature to its owner's hand.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Cost:    effects.DiscardCardsMatching(1, "an artifact card", game.Card.IsArtifact),
			Effect:  effects.ReturnThisPermanentToOwnersHand,
		}},
	})
}

package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reito Lantern — Artifact {2} (Conspiracy, S82 gap batch c015, #5557):
//
//	"{3}: Put target card from a graveyard on the bottom of its owner's
//	 library."
//
// Nantuko Tracer's tuck: the card goes to the bottom of its OWNER's library
// (CR 401.1), a card that left its graveyard in response is skipped (CR
// 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ea871b01-ebaf-4987-a2bf-949cdd367ad1",
		Name:         "Reito Lantern",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Put target card from a graveyard on the bottom of its owner's library.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.ManaCost("{3}"),
			Targets: effects.TargetCardInGraveyard("target card from a graveyard"),
			Effect:  effects.OldB621CardToBottomOfLibrary,
		}},
	})
}

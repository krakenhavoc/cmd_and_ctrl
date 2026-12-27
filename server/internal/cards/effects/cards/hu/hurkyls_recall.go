package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hurkyl's Recall — Instant {1}{U} (Antiquities, S82 OLD b888, #5640):
//
//	"Return all artifacts target player owns to their hand."
//
// Every artifact on the battlefield the target player OWNS, whoever controls it, returns to its owner's hand as
// one event (tokens cease to exist). A player who is no longer a legal target makes the spell do nothing
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ed1e5d24-c8a8-48fe-a88f-1003ad432477",
		Name:         "Hurkyl's Recall",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, HitsUntargetedPermanents: true},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve:    effects.OldB888HurkylsRecall,
	})
}

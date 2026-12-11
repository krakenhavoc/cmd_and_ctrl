package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fade from Memory — Instant {B} (Onslaught):
//
//	"Exile target card from a graveyard.
//	 Cycling {B}"
//
// Beckon Apparition's clause without the token, and the shared cycling
// ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7c943883-06af-45a4-b5ed-b4564835dbb0",
		Name:         "Fade from Memory",
		Purpose:      game.Purpose{Answers: game.AnswerGraveyard},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCardInGraveyard("target card from a graveyard"),
		OnResolve:    effects.ExileTargetCardsOnResolve,
		Activated:    []effects.ActivatedAbility{effects.Cycling("{B}")},
	})
}

package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Smother — Instant {1}{B} (Duel Decks: Phyrexia vs. the Coalition, S82 gap
// batch c012, #5548):
//
//	"Destroy target creature with mana value 3 or less. It can't be
//	 regenerated."
//
// Terminate's no-regeneration destroy (DestroyTheTargetPermanentNoRegen) over
// a creature whose mana value is 3 or less, as the spell is cast and again as
// it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "acdf9fb0-96eb-4520-bd4b-b6480c7c9b29",
		Name:         "Smother",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature with mana value 3 or less", effects.ManaValueLE(3)),
		OnResolve:    effects.DestroyTheTargetPermanentNoRegen,
	})
}

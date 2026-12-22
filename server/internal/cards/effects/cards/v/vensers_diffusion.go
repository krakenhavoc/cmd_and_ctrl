package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Venser's Diffusion — Instant {2}{U} (Future Sight, #5594):
//
//	"Return target nonland permanent or suspended card to its owner's hand."
//
// Clockspinning's "permanent or suspended card" clause with the permanent
// narrowed to nonland (OldD092NonlandPermanentOrSuspendedCard): a card in exile
// with suspend and a time counter on it goes to its owner's hand like a
// permanent does, the bounce routing it from whichever zone it is in. The
// target is judged again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "048f4bb9-c5da-42d4-9af0-bd8754afce1a",
		Name:         "Venser's Diffusion",
		Completeness: effects.CompletenessFull,
		Targets:      effects.OldD092NonlandPermanentOrSuspendedCard(),
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByBounce: true},
		OnResolve:    effects.BounceTheTarget,
	})
}

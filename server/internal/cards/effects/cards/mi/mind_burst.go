package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mind Burst — Sorcery {1}{B} (Odyssey, S82 gap batch d016, #5613):
//
//	"Target player discards X cards, where X is one plus the number of cards
//	 named Mind Burst in all graveyards."
//
// X is counted as the spell resolves, with the spell itself still on the stack,
// so it does not count itself; the target chooses the cards (CR 701.9a). The
// names are read by OldB560CardsNamedInEachGraveyard. A target that has become
// illegal makes the spell fizzle (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "efc32c4a-ad84-400d-b79f-5861a3e4fa2f",
		Name:         "Mind Burst",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve:    effects.OldD016MindBurst,
	})
}

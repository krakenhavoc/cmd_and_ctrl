package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Life Burst — Instant {1}{W} (Odyssey, S82 gap batch d016, #5613):
//
//	"Target player gains 4 life, then gains 4 life for each card named Life
//	 Burst in each graveyard."
//
// Two gains, as printed (a lifegain trigger sees both), the second counted as the
// spell resolves with the spell itself still on the stack, so it does not count
// itself. The names are read by OldB560CardsNamedInEachGraveyard. A target that
// has become illegal makes the spell fizzle (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc10544f-dd30-4d4a-b6e6-bbed7d1ed4a7",
		Name:         "Life Burst",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerValue, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, LifeGain: 4})},
		OnResolve:    effects.OldD016LifeBurst,
	})
}

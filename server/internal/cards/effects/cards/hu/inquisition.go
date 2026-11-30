package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Inquisition — Sorcery {2}{B} (The Dark, S82 OLD b857, #5638):
//
//	"Target player reveals their hand. Inquisition deals damage to that player equal to the number of
//	 white cards in their hand."
//
// The hand is revealed (CR 701.20), then the white cards in it are counted as it stands (CR 608.2h),
// so a card's colour is read from its characteristics in hand. No white card, no damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9178253e-0d89-450d-a93b-ed4765e945db",
		Name:         "Inquisition",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.OldB857RevealHandThenDamagePerWhiteCard(ctx)
		},
	})
}

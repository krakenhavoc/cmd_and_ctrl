package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thoughtlace — Instant {U} (Limited Edition Alpha, S82 OLD b898, #5642):
//
//	"Target spell or permanent becomes blue. (Mana symbols on that
//	 permanent remain unchanged.)"
//
// A layer 5 colour change with no duration on a spell on the stack (pinned
// to that stack object) or on a permanent (OldB898TargetBecomesColor). Mana
// symbols are never touched, so the mana value and colour identity stay.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6452b6a6-6235-46a3-a712-a26592450438",
		Name:         "Thoughtlace",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetSpellOrPermanent("target spell or permanent", nil, nil),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.OldB898TargetBecomesColor(ctx, "U", "Thoughtlace — becomes blue")
		},
	})
}

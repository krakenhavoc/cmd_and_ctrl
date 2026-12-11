package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Purelace — Instant {W} (Limited Edition Alpha, S82 OLD b898, #5642):
//
//	"Target spell or permanent becomes white. (Mana symbols on that
//	 permanent remain unchanged.)"
//
// A layer 5 colour change with no duration on a spell on the stack (pinned
// to that stack object) or on a permanent (OldB898TargetBecomesColor). Mana
// symbols are never touched, so the mana value and colour identity stay.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3773001a-8868-49ec-a406-298cf72359c2",
		Name:         "Purelace",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetSpellOrPermanent("target spell or permanent", nil, nil),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.OldB898TargetBecomesColor(ctx, "W", "Purelace — becomes white")
		},
	})
}

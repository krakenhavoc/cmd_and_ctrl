package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lifelace — Instant {G} (Limited Edition Alpha, S82 OLD b898, #5642):
//
//	"Target spell or permanent becomes green. (Mana symbols on that
//	 permanent remain unchanged.)"
//
// A layer 5 colour change with no duration on a spell on the stack (pinned
// to that stack object) or on a permanent (OldB898TargetBecomesColor). Mana
// symbols are never touched, so the mana value and colour identity stay.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eec1de80-4b3d-481d-a235-c299e0381830",
		Name:         "Lifelace",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetSpellOrPermanent("target spell or permanent", nil, nil),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.OldB898TargetBecomesColor(ctx, "G", "Lifelace — becomes green")
		},
	})
}

package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sylvan Paradise — Instant {G} (Legends, S82 OLD batch 877, #5639):
//
//	"One or more target creatures become green until end of turn."
//
// A layer 5 colour change over every legal target (CR 613.1e); a target that
// has gone illegal is skipped and the rest still change (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91693cad-3233-440a-b2f0-fe4d8b17ed42",
		Name:         "Sylvan Paradise",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetCreature("one or more target creatures").WithCount(1, 0),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB877TargetsBecomeColor("Sylvan Paradise", "G")(ctx.Game, item)
		},
	})
}

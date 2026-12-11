package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sea Kings' Blessing — Instant {U} (Legends, S82 OLD batch 877, #5639):
//
//	"One or more target creatures become blue until end of turn."
//
// A layer 5 colour change over every legal target (CR 613.1e); a target that
// has gone illegal is skipped and the rest still change (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6ea475e-61ba-487b-b7e9-683845a90b73",
		Name:         "Sea Kings' Blessing",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetCreature("one or more target creatures").WithCount(1, 0),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB877TargetsBecomeColor("Sea Kings' Blessing", "U")(ctx.Game, item)
		},
	})
}

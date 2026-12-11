package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Heaven's Gate — Instant {W} (Legends, S82 OLD batch 877, #5639):
//
//	"One or more target creatures become white until end of turn."
//
// A layer 5 colour change over every legal target (CR 613.1e); a target that
// has gone illegal is skipped and the rest still change (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fafdba94-51cd-413c-82f3-eb294825c6ca",
		Name:         "Heaven's Gate",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetCreature("one or more target creatures").WithCount(1, 0),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB877TargetsBecomeColor("Heaven's Gate", "W")(ctx.Game, item)
		},
	})
}

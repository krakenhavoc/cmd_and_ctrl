package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Touch of Darkness — Instant {B} (Legends, S82 OLD batch 877, #5639):
//
//	"One or more target creatures become black until end of turn."
//
// A layer 5 colour change over every legal target (CR 613.1e); a target that
// has gone illegal is skipped and the rest still change (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "73648693-c67f-454b-83e2-1d1787437a2a",
		Name:         "Touch of Darkness",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetCreature("one or more target creatures").WithCount(1, 0),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB877TargetsBecomeColor("Touch of Darkness", "B")(ctx.Game, item)
		},
	})
}

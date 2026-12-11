package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dwarven Song — Instant {R} (Legends, S82 OLD batch 877, #5639):
//
//	"One or more target creatures become red until end of turn."
//
// A layer 5 colour change over every legal target (CR 613.1e); a target that
// has gone illegal is skipped and the rest still change (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "29b7a220-cfcf-4b44-a5fb-737fd47d46cb",
		Name:         "Dwarven Song",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetCreature("one or more target creatures").WithCount(1, 0),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB877TargetsBecomeColor("Dwarven Song", "R")(ctx.Game, item)
		},
	})
}

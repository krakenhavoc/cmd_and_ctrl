package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Baffling Defenses — Instant {1}{W} (Alchemy: Jumpstart 2021, S82 GAP7
// f115, #6479):
//
//	"Target creature's base power perpetually becomes 0."
//
// A perpetual layer 7b change to the target's card (S7-04): base power 0
// in every zone, with later pumps and counters still adding on top and
// the toughness untouched.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "108c6fc6-6a6a-4f73-ba2b-ac8803f9801c",
		Name:         "Baffling Defenses",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.PerpetuallyModify{Target: 0, Mods: []game.Mod{game.SetBasePowerMod(0)}}.Apply(ctx)
		},
	})
}

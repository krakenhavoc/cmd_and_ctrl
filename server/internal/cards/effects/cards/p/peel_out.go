package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Peel Out — Instant {1}{G} (Unknown Event, S82 gap7 f065, #6479):
//
//	"Prevent all combat damage that would be dealt this turn. Create a
//	 colorless artifact token named Banana with "{T}, Sacrifice this token:
//	 Add {R} or {G}. You gain 2 life.""
//
// Fog's prevention, then Kibo, Uktabi Prince's Banana for the caster.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "39b29539-ea4a-4a16-ac83-adf648918366",
		Name:         "Peel Out",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, Answers: game.AnswerPrevent, PreventsCombatDamageOnly: true, ShieldsController: true},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.PreventAllCombatDamageThisTurn{Label: "Peel Out: prevent combat damage"}).Apply(ctx); err != nil {
				return err
			}
			return effects.CreateToken{Controller: item.Controller, Template: effects.GapB154BananaToken(), N: 1}.Apply(ctx)
		},
	})
}

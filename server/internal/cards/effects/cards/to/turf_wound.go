package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Turf Wound — Instant {2}{R}:
//
//	"Target player can't play lands this turn.
//	 Draw a card."
//
// ADR 0109 §4 (#1895). The ban is a stored ModCantPlayLands record on
// the target (CantPlayLandsThisTurn), because the spell is gone the
// moment it resolves. The caster draws whether or not the target was
// still legal: a target that has gone makes the spell fizzle only when
// every target is illegal (CR 608.2b), and then nothing runs.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8dc48180-1482-40c4-8c5f-1724018e9c5b",
		Name:         "Turf Wound",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerRestrict},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.CantPlayLandsThisTurn{}).Apply(ctx); err != nil {
				return err
			}
			return effects.DrawCards{Player: item.Controller, N: 1}.Apply(ctx)
		},
	})
}

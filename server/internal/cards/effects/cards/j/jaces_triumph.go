package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jace's Triumph — Sorcery {2}{U} (War of the Spark, #5520):
//
//	"Draw two cards. If you control a Jace planeswalker, draw three cards
//	 instead."
//
// The Jace clause is read as the spell resolves (CR 608.2): a Jace
// planeswalker is a planeswalker with the subtype Jace (CR 205.3j), the
// same read as Gideon's Triumph.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bfcffe67-7db6-41bb-bfcc-400cbb8c8a9c",
		Name:         "Jace's Triumph",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			n := 2
			if effects.B42ControlsPlaneswalkerNamed(ctx.Game, ctx.Controller(), "Jace") {
				n = 3
			}
			return effects.DrawCards{Player: uuid.Nil, N: n}.Apply(ctx)
		},
	})
}

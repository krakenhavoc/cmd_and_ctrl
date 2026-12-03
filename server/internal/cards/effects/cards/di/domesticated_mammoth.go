package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Domesticated Mammoth — Snow Creature — Mammoth {1}{G}, 5/4 (Mystery Booster 2
// playtest, S82 gap7 f038, #6479):
//
//	"Domesticated Mammoth enters with a token copy of Pacifism attached to it."
//
// "Enters with" is part of the entry, not a trigger, so nobody gets a window to
// respond (Spec.AsEntersOthers, run after the Mammoth has landed and before any
// event announces it). The token is a copy of Pacifism's printed record
// (the conjurable records, ADR 0099), created under the Mammoth's controller
// attached to the Mammoth, and Pacifism's own catalog entry then keeps it from
// attacking or blocking (CR 707.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cc8e3f5e-53b6-4376-a44f-d8a650db2c22",
		Name:         "Domesticated Mammoth",
		Completeness: effects.CompletenessFull,
		AsEntersOthers: func(self *game.Card, ctx *effects.Context) error {
			return effects.F038AttachPacifismTokenTo(ctx.Game, self)
		},
	})
}

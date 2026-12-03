package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Herald's Reveille — Sorcery {U} (Alchemy: The Lost Caverns of Ixalan,
// S82 GAP7 batch f108, #6479):
//
//	"Draw a card. If a permanent you controlled explored this turn, seek a
//	 Merfolk card instead."
//
// "Explored this turn" is read off this turn's events as the spell resolves:
// an explore (CR 701.44) by a permanent of the caster's, which has since left
// the battlefield or not. Then no card is drawn and the seek (seek.go, seam
// S7-03) finds one Merfolk card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d533b356-ffa6-44b5-a501-a06954b9345b",
		Name:         "Herald's Reveille",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		OnResolve: effects.ResolveSteps(effects.Instruction(func(ctx *effects.Context) error {
			me := ctx.Controller()
			for _, ev := range ctx.Game.EventsThisTurn() {
				if ev.Kind == game.EventExplored && ev.Actor == me {
					return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.HasSubtypeWord("Merfolk") }}.Apply(ctx)
				}
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		})),
	})
}

package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Visions — Sorcery {W} (Legends, S82 OLD batch 877, #5639):
//
//	"Look at the top five cards of target player's library. You may then have
//	 that player shuffle that library."
//
// A look (CR 701.20): only the caster learns the five cards. The shuffle is
// the caster's choice and the target player's library is the one shuffled;
// shuffling makes every known card unknown again.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "448fa4e3-7269-446b-8089-675bc1bff5f9",
		Name:         "Visions",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldB877Visions(ctx.Game, item)
		},
	})
}

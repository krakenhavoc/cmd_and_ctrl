package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Typhoon — Sorcery {2}{G} (Legends, S82 OLD batch 868, #5639):
//
//	"Typhoon deals damage to each opponent equal to the number of Islands that
//	 player controls."
//
// Treacherous Terrain's shape: each opponent is dealt their own count, read as
// the spell resolves (CR 120.3). An "Island" is a land with the Island
// subtype, not only a basic one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ef295a34-0325-49dd-87a6-546dde395082",
		Name:         "Typhoon",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			is := effects.IsLandWithSubtype(ctx.TextSubtype("Island"))
			return effects.S82BnsB09DamageEachOpponentBy(ctx, func(opp uuid.UUID) int {
				n := 0
				for _, c := range ctx.Game.BattlefieldCardsForEffect() {
					if c.Controller == opp && is(c) {
						n++
					}
				}
				return n
			})
		},
	})
}

package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Yawgmoth's Testament — Sorcery {2}{B} (Mystery Booster 2 playtest, S82 gap7 batch f044, #6479):
//
//	"Until end of turn, you may play face-up cards you own from exile.
//	 If a card would be put into your graveyard or exile from anywhere this turn, put it on the
//	 bottom of your library instead."
//
// Yawgmoth's Will's two halves, with exile for the graveyard: a standing permission over the
// shared exile zone narrowed to cards you own (and, as for every exile permission, cards a player
// can see), and a turn-long CR 614 replacement (game.ModBottomInsteadOfYourGraveyardOrExile) that
// sends a card you own headed for a graveyard or for exile to the bottom of its owner's library.
// Like the Will, the Testament's own replacement is registered while it resolves, so the Testament
// itself goes to the bottom of the library rather than to the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "74b1db17-636d-40ba-8752-276e80b603a6",
		Name:         "Yawgmoth's Testament",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			perm := game.CastPermission{
				Player: ctx.Controller(),
				Zone:   game.ZoneExile,
				Scope:  game.ScopeStanding,
				Source: ctx.Source(),
				Label:  "Play face-up cards you own from exile",
			}
			perm.Filter.OwnedByHolder = true
			ctx.Game.GrantCastPermissionForEffect(perm)
			ctx.Game.BottomInsteadOfYourGraveyardOrExileThisTurnForEffect(ctx.Source(), ctx.Controller(),
				"bottom of your library instead of your graveyard or exile this turn")
			return nil
		},
	})
}

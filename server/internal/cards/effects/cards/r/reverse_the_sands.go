package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reverse the Sands — Sorcery {6}{W}{W} (Planar Chaos, #5537):
//
//	"Redistribute any number of players' life totals. (Each of those
//	 players gets one life total back.)"
//
// The redistribute_life prompt (game/redistribute_life.go): the caster
// hands the table's life totals back out among the players, each total to
// one player; a player given their own total back is a player not chosen.
// Each new total is set by gaining or losing the difference (CR 119.5). A
// player who can't gain life can't receive a higher total, nor one who
// can't lose life a lower one (CR 119.7, 119.8); such an answer is
// refused and asked again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b353f0ab-266c-4448-b93b-fafb68b03765",
		Name:         "Reverse the Sands",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			ctx.Game.AskRedistributeLifeForEffect(ctx.Controller(), ctx.Source(),
				"Reverse the Sands — redistribute any number of players' life totals")
			return nil
		},
	})
}

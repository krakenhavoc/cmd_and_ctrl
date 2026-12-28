package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mind Grind — Sorcery {X}{U}{B} (Gatecrash, #5565):
//
//	"Each opponent reveals cards from the top of their library until they
//	 reveal X land cards, then puts all cards revealed this way into their
//	 graveyard. X can't be 0."
//
// "X can't be 0" is Spec.XFloor (game/x_floor.go): a cast announcing X = 0 is
// refused. Each opponent's run is revealed and put into the graveyard in turn,
// the Xth land included; a library with fewer than X lands goes whole. That
// isn't a mill.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8965ca34-5ea2-4797-9093-5a8ee02bfa43",
		Name:         "Mind Grind",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		XFloor:       1,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, opp := range ctx.Opponents() {
				if err := effects.RevealUntilLandsIntoGraveyard(ctx, opp, ctx.X(), game.KeyedTail{}); err != nil {
					return err
				}
			}
			return nil
		},
	})
}

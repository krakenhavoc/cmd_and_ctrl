package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lost Hours — Sorcery {1}{B} (Future Sight, S82, #5594):
//
//	"Target player reveals their hand. You choose a nonland card from it. That
//	 player puts that card into their library third from the top."
//
// The revealed-hand pick (Duress's shape, narrowed to nonland cards) leaves the
// chosen card in the hand (Keep) and its continuation puts that card into its
// owner's library at depth three (TuckToLibraryAtDepthForEffect: a library
// shorter than that takes it on the bottom).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4a3f1110-919c-4fd0-8154-9c9441a7d770",
		Name:         "Lost Hours",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ChooseFromRevealedHand{
				Player: effects.TargetedPlayer(ctx),
				Filter: effects.Nonland(),
				Label:  "nonland card",
				Keep:   true,
				Then:   effects.OldD088LostHoursTuck,
			}.Apply(ctx)
		},
	})
}

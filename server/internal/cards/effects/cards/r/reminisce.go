package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reminisce — Sorcery {2}{U} (Duel Decks: Jace vs. Chandra, S82 OLD gap batch
// c017, #5567):
//
//	"Target player shuffles their graveyard into their library."
//
// Mnemonic Nexus's body for the one targeted player, even when the graveyard
// is empty (the library is shuffled either way). A target that is no longer
// legal makes the spell do nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "296c4d2b-e41c-416b-807e-5b4db638ec57",
		Name:         "Reminisce",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			player := effects.TargetedPlayer(ctx)
			if player == uuid.Nil {
				return nil
			}
			return effects.FinaleShuffleGraveyardIntoLibrary(ctx, player)
		},
	})
}

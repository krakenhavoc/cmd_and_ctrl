package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hymn to Tourach — Sorcery {B}{B} (Fallen Empires, #5637):
//
//	"Target player discards two cards at random."
//
// The random discard (CR 701.9b) through DiscardCards, the primitive
// for cards that print "at random". Any player may be targeted, the
// caster included. A hand of one card loses that card, and an empty
// hand loses nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "992d9a72-d34d-47d7-96fb-37f0efb515ef",
		Name:         "Hymn to Tourach",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 2}),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			player := effects.TargetedPlayer(ctx)
			if player == uuid.Nil {
				return nil
			}
			return effects.DiscardCards{Player: player, N: 2}.Apply(ctx)
		},
	})
}

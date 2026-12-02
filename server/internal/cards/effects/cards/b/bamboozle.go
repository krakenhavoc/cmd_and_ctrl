package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bamboozle — Sorcery {2}{U} (Odyssey, S82 gap batch d010, #5613):
//
//	"Target player reveals the top four cards of their library. You choose two
//	 of those cards and put them into that player's graveyard. Put the rest on
//	 top of their library in any order."
//
// The four are revealed to everyone; the caster picks two for the graveyard
// and then orders the rest on top. A library of fewer than four gives up what
// it has (two from three, the one card from one).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a1eccd85-d243-4d27-bf49-d3ac816159e4",
		Name:         "Bamboozle",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			player := effects.TargetedPlayer(ctx)
			if player == uuid.Nil {
				return nil
			}
			return effects.OldD010BuryTopCards(ctx, player, 4, 2, "Bamboozle", true)
		},
	})
}

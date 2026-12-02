package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dwell on the Past — Sorcery {G} (Torment, S82 gap d002, #5612):
//
//	"Target player shuffles up to four target cards from their graveyard into
//	 their library."
//
// Witness the Future's two clauses (the player, then up to four cards from that
// player's graveyard) and the shared TargetPlayerShufflesTheirCards: a legal
// player shuffles even when no card was picked or every pick has left, and an
// illegal player moves nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "08f361c5-bcb5-4a9b-9610-70609cdc047f",
		Name:         "Dwell on the Past",
		Completeness: effects.CompletenessFull,
		Targets: effects.Clauses(
			effects.TargetPlayer("target player"),
			effects.FromTargetPlayersGraveyard(
				effects.TargetCardInGraveyard("up to four target cards from their graveyard").WithCount(0, 4), 0),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.TargetPlayerShufflesTheirCards(ctx, ctx.Item.Targets, 0, 1)
		},
	})
}

package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Playtest Wish — Sorcery {2} (Unknown Event playtest, S82 seam S8-11,
// #6479):
//
//	"You may play a playtest card you own from outside the game this turn,
//	 and mana of any type can be spent to cast it."
//
// Wish's standing, one-use, until-end-of-turn right over the player's cards
// outside the game (ADR 0191, ADR 0198), narrowed to playtest cards (the
// printing's "playtest" promo type, PermissionFilter.PlaytestOnly) and with
// mana of any type spendable on the spell (CR 106.1b, CastPermission.AnyType),
// game.OutsidePlayPlaytestRightPermission. With a sideboard the player plays a
// playtest card from it; with the card database as the pool the naming pick
// offers only playtest cards. A playtest land counts (it is the turn's land
// drop).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "42ca6a59-cef4-4701-9a69-79dc1a70a655",
		Name:         "Playtest Wish",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			ctx.Game.GrantOutsidePlayPlaytestRightForEffect(ctx.Controller(), ctx.Source(), "Playtest Wish")
			return nil
		},
	})
}

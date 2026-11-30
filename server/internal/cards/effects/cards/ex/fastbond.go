package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fastbond — Enchantment {G} (Limited Edition Alpha, S82 OLD b900, #5642):
//
//	"You may play any number of lands on each of your turns.
//	 Whenever you play a land, if it wasn't the first land you played this
//	 turn, this enchantment deals 1 damage to you."
//
// The #6213 seam: UnlimitedLandPlays as the land-play allowance (CR 305.2) and
// the land play's own ordinal (LandPlayedAfterTheFirst), which does not move
// with the turn's tally after the land has landed. The ordinal is fixed in the
// event, so the intervening "if" (CR 603.4) holds as it resolves too.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:            "e27193b7-1a47-4555-865d-b1fd4c6d597f",
		Name:                "Fastbond",
		Completeness:        effects.CompletenessFull,
		AdditionalLandPlays: game.UnlimitedLandPlays,
		Purpose:             game.Purpose{ExtraLandDrops: game.UnlimitedLandPlays},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventZoneMove,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return source != nil && effects.LandPlayedAfterTheFirst(ev, source.Controller)
				},
				"Fastbond — 1 damage to you",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DealDamage{Source: item.SourceCardID, Target: item.Controller, Amount: 1}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

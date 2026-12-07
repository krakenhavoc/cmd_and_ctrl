package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Heart of a Duelist — Enchantment {1}{U} (Mystery Booster 2 playtest, S82,
// #6479):
//
//	"You may draw cards from anywhere in your library. (You don't get to look
//	 at them or reorder them while doing so.)
//	 When Heart of a Duelist enters the battlefield, draw a card."
//
// The engine's draw-from-anywhere declaration (game/draw_from_anywhere.go),
// read from the battlefield while the enchantment is there: each card its
// controller draws, the draw step's included, asks which position counted
// from the top to take, the top one by default, without showing a card.
// Its own enters trigger's draw already asks.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "b7608bd3-8e59-494b-a737-ee25a9b39db7",
		Name:              "Heart of a Duelist",
		Completeness:      effects.CompletenessFull,
		DrawsFromAnywhere: true,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Heart of a Duelist — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}

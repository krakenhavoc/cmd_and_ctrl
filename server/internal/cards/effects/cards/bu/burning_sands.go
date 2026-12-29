package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Burning Sands — Enchantment {3}{R}{R} (Odyssey, S82 gap batch d011, #5613):
//
//	"Whenever a creature dies, that creature's controller sacrifices a land of
//	 their choice."
//
// Any creature, any player's. The player who sacrifices is the one it died under
// (CR 603.10a), not necessarily its owner; they choose the land. With no land
// nothing is sacrificed (CR 701.21a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "262dd956-d90d-4782-91b6-6d183ec08b6c",
		Name:         "Burning Sands",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.DiedCreature(ev, g)
				return ok
			}, "Burning Sands — that creature's controller sacrifices a land of their choice", effects.OldD011BurningSandsSacrifice)),
		},
	})
}

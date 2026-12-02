package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gibbering Descent — Enchantment {4}{B}{B} (Future Sight, S82, #5594):
//
//	"At the beginning of each player's upkeep, that player loses 1 life and
//	 discards a card.
//	 Hellbent — Skip your upkeep step if you have no cards in hand.
//	 Madness {2}{B}{B}"
//
// Every player's upkeep triggers it (Roiling Vortex's condition), the life
// loss first and then a discard the player chooses. Hellbent is a skip of the
// controller's own upkeep while their hand is empty (CR 500.11, the replacement
// Necropotence uses for the draw step), so the trigger never happens on it.
// Madness is the shared keyword.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fbf6f677-d96b-406a-bc6f-4b244df72c7b",
		Name:         "Gibbering Descent",
		Completeness: effects.CompletenessFull,
		Madness:      "{2}{B}{B}",
		Replacements: []game.ReplacementEffect{effects.OldD087SkipYourUpkeepWhileHellbent()},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Actor != uuid.Nil
			}, "Gibbering Descent — that player loses 1 life and discards a card", effects.OldD087EachUpkeepLoseLifeAndDiscard),
		},
	})
}

package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aven Shrine — Enchantment {1}{W}{W} (Odyssey, S82 gap batch d010, #5613):
//
//	"Whenever a player casts a spell, that player gains X life, where X is the
//	 number of cards in all graveyards with the same name as that spell."
//
// Any player's cast triggers it, and the caster gains the life. X is counted as
// the trigger resolves, which is before the spell does, so the spell itself is
// not yet in a graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "09c450cf-5f22-45c2-86ed-21b85552a96f",
		Name:         "Aven Shrine",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.AnyPlayer, "Aven Shrine — that player gains X life, where X is the number of cards in all graveyards with the same name as that spell", effects.OldD010AvenShrineGain),
		},
	})
}

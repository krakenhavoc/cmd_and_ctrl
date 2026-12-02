package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cabal Shrine — Enchantment {1}{B}{B} (Odyssey, S82 gap batch d011, #5613):
//
//	"Whenever a player casts a spell, that player discards X cards, where X is
//	 the number of cards in all graveyards with the same name as that spell."
//
// Aven Shrine's count, taken as the trigger resolves (before the spell does, so
// the spell is not yet in a graveyard); the caster discards that many.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3a1b4d0f-7051-4913-bced-bf7596b36668",
		Name:         "Cabal Shrine",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.AnyPlayer, "Cabal Shrine — that player discards X cards, where X is the number of cards in all graveyards with the same name as that spell", effects.OldD011CabalShrineDiscard),
		},
	})
}

package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cephalid Shrine — Enchantment {1}{U}{U} (Odyssey, S82 gap batch d011, #5613):
//
//	"Whenever a player casts a spell, counter that spell unless that player pays
//	 {X}, where X is the number of cards in all graveyards with the same name as
//	 the spell."
//
// Any player's spell. X is counted as the trigger resolves, from the spell as it
// is on the stack (so it is not in a graveyard); with X of zero the payment is
// {0} and the spell is not countered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "95f05f77-bdc3-4799-910b-5ca7ffadffe3",
		Name:         "Cephalid Shrine",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverAPlayerCastsCounterUnlessPays("Cephalid Shrine — counter that spell unless that player pays {X}, where X is the number of cards in all graveyards with the same name as the spell", nil, effects.OldD011CephalidShrineCost),
		},
	})
}

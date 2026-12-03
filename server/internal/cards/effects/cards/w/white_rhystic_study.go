package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// White Rhystic Study — Enchantment {2}{W} (Unknown Event, S82 gap7 f080,
// #6479):
//
//	"Whenever an opponent casts a spell, you may draw a card unless that
//	 player pays {1}."
//
// Rhystic Study's text in white: the same cast trigger, the caster's pay-{1}
// question and, when it goes unpaid, the controller's "draw a card?"
// (effects.RhysticTrigger), with the card's own continuation keys.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "40784a5b-2e3c-4ceb-a1e8-88428a13f409",
		Name:         "White Rhystic Study",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.RhysticTrigger("White Rhystic Study", "pay-unless/white-rhystic-study-may-draw", "confirm/white-rhystic-study-draw"),
		},
	})
}

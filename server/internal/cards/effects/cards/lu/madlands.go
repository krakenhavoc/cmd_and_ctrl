package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Madlands — Land (Mystery Booster 2 playtest, #5465):
//
//	"Madlands enters the battlefield tapped.
//	 {T}: Add {B} or {R}.
//	 Madness {0} (If you discard this card, discard it into exile. When you
//	 do, play it for its madness cost or put it into your graveyard. You
//	 can play a land only during your turn and only if you have an
//	 available land play remaining.)"
//
// Madness is the engine's (game/madness.go): the discard into exile, then
// the trigger. For a land the trigger's "may" is a land play during its
// resolution (offerMadnessLandPlayLocked): asked only when it is the
// owner's turn and they have a land play left, it spends that land play,
// and a decline (or no play available) puts the card into the graveyard.
// Played this way it still enters tapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f6521057-432a-4ff7-a400-3bb8d3275c27",
		Name:         "Madlands",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{B|R}",
			Label:    "Add {B} or {R}",
		}},
		Madness: "{0}",
	})
}

package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rift — Legendary Land (Mystery Booster 2 playtest, S82 GAP7 batch f135,
// #6479):
//
//	"Before drawing your hand, you may start the game with Rift in your
//	 opening hand. If you do, draw one fewer card. (Mulligans continue as
//	 normal.)
//	 Rift enters tapped.
//	 {T}: Add {C}."
//
// The first ability is Spec.StartInOpeningHand (S7-06,
// game/starting_deck.go): as the deal begins its owner is asked, and the
// deal waits for the answer; a yes puts Rift into the hand after the
// library is shuffled and the draw is one card fewer (CR 103.5's starting
// hand size of seven is unchanged, so a mulligan draws seven as normal).
// The rest is a tapland's enters-tapped replacement (CR 614.1d) and mana
// ability (CR 605.1a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:           "497f00c7-8ba9-4b33-a46c-34549fdf487a",
		Name:               "Rift",
		Completeness:       effects.CompletenessFull,
		StartInOpeningHand: true,
		Replacements:       []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{
			{Cost: effects.ManaAbilityCost{Tap: true}, Produced: "{C}", Label: "Add {C}"},
		},
	})
}

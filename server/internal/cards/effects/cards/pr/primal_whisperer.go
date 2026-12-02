package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Primal Whisperer — Creature — Elf Soldier {4}{G}, 2/2 (Legions, S82 OLD gap
// batch d035, #5609):
//
//	"This creature gets +2/+2 for each face-down creature on the battlefield.
//	 Morph {3}{G} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)"
//
// Counted live over every player's face-down creatures (layer 7c). Face down the
// Whisperer is a plain 2/2 with no abilities (CR 708.2a) and gets nothing; turned
// face up it counts the other face-down creatures.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "dfe51046-12db-4be8-a4b4-ffa6359cac15",
		Name:             "Primal Whisperer",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}{G}")},
		Static:           []game.StaticAbility{effects.OldD035GetsPerFaceDownCreature(2)},
	})
}

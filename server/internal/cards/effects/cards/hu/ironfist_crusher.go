package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ironfist Crusher — Creature — Human Soldier {4}{W}, 2/4 (Onslaught, S82 gap
// batch d046, #5610):
//
//	"This creature can block any number of creatures.
//	 Morph {3}{W}"
//
// Palace Guard's block-any-number static on itself (CR 509.1b), and the keyword's
// face-down cast for {3} with the {3}{W} turn-up. Face down it is a 2/2 with no
// abilities, so it blocks one creature again until it is turned up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "ba4c9337-4cdf-44d8-849b-ffd808e5407d",
		Name:             "Ironfist Crusher",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}{W}")},
		Static:           []game.StaticAbility{effects.CanBlockAnyNumber(effects.SelfOnly)},
	})
}

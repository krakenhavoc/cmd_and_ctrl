package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fallen Cleric — Creature — Zombie Cleric {4}{B}, 4/2 (Onslaught):
//
//	"Protection from Clerics
//	 Morph {4}{B}"
//
// Face down it is a 2/2 with no protection (CR 708.2a); face up it has it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "7330201a-41ff-44bf-a623-2ed062878c58",
		Name:             "Fallen Cleric",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"protection from Clerics"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{4}{B}")},
	})
}

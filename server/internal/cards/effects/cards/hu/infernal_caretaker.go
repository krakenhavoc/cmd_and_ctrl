package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Infernal Caretaker — Creature — Human Cleric {3}{B}, 2/2 (Legions, S82 OLD gap
// batch d034, #5609):
//
//	"Morph {3}{B}
//	 When this creature is turned face up, return all Zombie cards from all
//	 graveyards to their owners' hands."
//
// The graveyards of every seat are read as the trigger resolves; only cards
// that are Zombies as printed (a changeling card counts) return, each to its
// owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "bd310727-1091-4474-8d9e-ce56f7dac7c1",
		Name:             "Infernal Caretaker",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp("Infernal Caretaker — return all Zombie cards from all graveyards to their owners' hands", effects.OldD034ReturnZombiesFromGraveyards),
		},
	})
}

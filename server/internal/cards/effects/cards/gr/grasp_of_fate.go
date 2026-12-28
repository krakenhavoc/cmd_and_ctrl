package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Grasp of Fate — Enchantment {1}{W}{W}:
//
//	"When this enchantment enters, for each opponent, exile up to one
//	 target nonland permanent that player controls until this
//	 enchantment leaves the battlefield."
//
// One up-to-one clause per opponent, each bound to that opponent
// (perOpponentClauses). An enchantment that has already left by
// resolution exiles nothing (CR 610.3c); the exiled cards return as it
// leaves, tokens ceasing to exist.
func init() {
	exile := effects.WhenThisEnters("Grasp of Fate — exile a nonland permanent of each opponent until it leaves", effects.CmdrB1GraspExileEach)
	exile.Purpose.ExilesUntilLeaves = true
	exile.Targets = effects.PerOpponentClauses(game.MaxOpponents, "nonland permanent", effects.Nonland())
	effects.Register(effects.Spec{
		OracleID:     "1b26a54f-6c27-4940-b77e-2a66175c5eff",
		Name:         "Grasp of Fate",
		Completeness: effects.CompletenessFull,
		// #7986: the bot prices the exile by each opponent's best
		// nonland permanent (enter_exile_each.go).
		Purpose:   game.Purpose{EntersExilesEachOpponent: true},
		Triggered: []game.TriggeredAbility{exile},
	})
}

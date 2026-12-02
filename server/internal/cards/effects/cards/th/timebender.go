package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Timebender — Creature — Human Wizard {U}, 1/1 (Planar Chaos, S82, #5595):
//
//	"Morph {U}
//	 When this creature is turned face up, choose one —
//	 • Remove two time counters from target permanent or suspended card.
//	 • Put two time counters on target permanent with a time counter on it or
//	 suspended card."
//
// Morph is the shared face-down cast; the turned-face-up trigger is modal and
// each bullet names its own target (a permanent or a suspended card in exile,
// the second bullet only one that has a time counter). Removing takes up to
// two counters (CR 122.1).
//
// No simplification.
func init() {
	t := effects.WhenThisIsTurnedFaceUp("Timebender — choose one", func(*game.Game, *game.StackItem) error { return nil })
	t.Modes = effects.OldD085TimeCounterModes(
		"Remove two time counters from target permanent or suspended card.",
		"Put two time counters on target permanent with a time counter on it or suspended card.",
		func(*effects.Context) int { return 2 })
	effects.Register(effects.Spec{
		OracleID:         "efa3e524-1591-4036-81ec-74199cee25aa",
		Name:             "Timebender",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{U}")},
		Triggered:        []game.TriggeredAbility{t},
	})
}

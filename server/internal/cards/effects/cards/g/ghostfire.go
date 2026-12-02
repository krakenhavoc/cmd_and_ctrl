package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ghostfire — Instant {2}{R} (Time Spiral, #5594):
//
//	"Ghostfire is colorless.
//	 Ghostfire deals 3 damage to any target."
//
// The first line is a characteristic-defining ability (CR 604.3): the card
// is colourless in every zone although its cost has a red pip. It rides
// Spec.PrintedColorless, read in the colour baseline where devoid is
// (game/devoid.go), so a "red source" protection or prevention does not see
// it and a copy of it is colourless too.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "3479a4e6-c67d-4958-8a47-43d3a2f69bb1",
		Name:             "Ghostfire",
		Completeness:     effects.CompletenessFull,
		PrintedColorless: true,
		Targets:          effects.TargetAny(),
		Purpose:          game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 3)), Answers: game.AnswerRemove},
		OnResolve:        effects.DamageToFirstTargetStep(3),
	})
}

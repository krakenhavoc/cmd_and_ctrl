package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shadowmoor Draw Spell — Instant {3}{U} (Unknown Event playtest, S8-31,
// #6479):
//
//	"Untap Convoke (Each tapped creature that you untap while casting this
//	 spell pays for {1} or one mana of that creature's color. This counts
//	 as convoke.)
//	 Draw two cards."
//
// Untap convoke is convoke's tap cost with game.TapPermanentsCost.Untaps:
// the caster names tapped creatures they control that can become untapped,
// each pays {1} or one mana of its colour (CR 702.51a's clause), and each
// is untapped with the spell on the stack. It keeps convoke's key, so it
// counts as convoke.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6b0106d1-a2a3-42f8-ae98-c27a7a9493d6",
		Name:         "Shadowmoor Draw Spell",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2, Answers: game.AnswerValue},
		TapCost: &game.TapPermanentsCost{
			Key:         "convoke",
			Label:       "Untap Convoke",
			ColorClause: true,
			Untaps:      true,
			Spec: effects.TargetCreature("a tapped creature you control",
				effects.YouControl(), effects.TappedPermanent()),
		},
		OnResolve: effects.ResolveSteps(effects.DrawCards{N: 2}),
	})
}

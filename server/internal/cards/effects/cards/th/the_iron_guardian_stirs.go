package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Iron Guardian Stirs — Scheme (Archenemy: Nicol Bolas, GAP7 batch f221,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, create a 4/6 colorless Golem artifact
//	 creature token."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "56050889-6486-4a13-a2a2-0516494c7814",
		Name:         "The Iron Guardian Stirs",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("The Iron Guardian Stirs — create a 4/6 colorless Golem artifact creature",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("4/6 colorless Golem artifact creature"), N: 1})),
		},
	})
}

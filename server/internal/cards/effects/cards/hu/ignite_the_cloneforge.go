package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ignite the Cloneforge! — Scheme (Archenemy: Nicol Bolas, GAP7 batch f219,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, create a token that's a copy of
//	 target permanent an opponent controls."
//
// The copy takes the copiable values of the target as it last existed if it
// left (CR 707.2, 608.2h) and is controlled by the archenemy; a target that is
// no longer legal does nothing (CR 608.2b).
//
// No simplification.
func init() {
	const name = "Ignite the Cloneforge!"
	trigger := effects.WhenYouSetThisSchemeInMotion(name+" — create a token that's a copy of target permanent an opponent controls",
		effects.GapB92CopyTheChosenToken)
	trigger.Targets = effects.TargetPermanent("target permanent an opponent controls", effects.OpponentControls())
	effects.Register(effects.Spec{
		OracleID:     "278f7c4e-77b4-427e-8925-511bcd7852cf",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered:    []game.TriggeredAbility{trigger},
	})
}

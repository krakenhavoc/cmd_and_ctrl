package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pardic Arsonist — Creature — Human Barbarian {2}{R}{R}, 3/3 (Torment,
// #5612):
//
//	"Threshold — As long as there are seven or more cards in your
//	 graveyard, this creature has "When this creature enters, it deals
//	 3 damage to any target.""
//
// Cephalid Sage's shape (ThresholdEntersTrigger): the granted enters
// ability exists only if the graveyard held seven cards as the Arsonist
// entered, and its target is chosen as the trigger is put on the stack
// (CR 603.3d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9ece4b78-9554-4e4e-8491-68a6091f9c6a",
		Name:         "Pardic Arsonist",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.ThresholdEntersTrigger("Pardic Arsonist — 3 damage to any target", effects.DamageToFirstTarget(3)), effects.TargetAny()),
		},
	})
}

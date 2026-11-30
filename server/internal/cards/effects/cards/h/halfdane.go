package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Halfdane — Legendary Creature — Shapeshifter {1}{W}{U}{B}, 3/3 (Legends, S82
// OLD batch 878, #5639):
//
//	"At the beginning of your upkeep, Halfdane's base power and toughness become
//	 equal to the power and toughness of target creature other than Halfdane
//	 until the end of your next upkeep."
//
// The values are the target's as the trigger resolves, fixed for the effect
// (CR 611.2c), and set at layer 7b over Halfdane's own base values. The
// duration is the #6229 seam: it lasts through the rest of this upkeep and the
// whole of the next, so the new trigger of the next upkeep replaces it as the
// later timestamp. With no other creature the trigger has no target and is
// removed (CR 603.3d).
//
// No simplification.
func init() {
	const label = "Halfdane — base power and toughness become equal to the target creature's until the end of your next upkeep"
	trigger := effects.AtYourUpkeep(label, effects.OldB878HalfdaneCopiesStats(label))
	trigger.Targets = effects.Another(effects.TargetCreature("target creature other than Halfdane"))
	effects.Register(effects.Spec{
		OracleID:     "2ee13155-a3b8-4cad-8e68-5d2c5aba3bb4",
		Name:         "Halfdane",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{trigger},
	})
}

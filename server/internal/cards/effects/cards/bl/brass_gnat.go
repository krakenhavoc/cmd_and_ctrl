package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Brass Gnat — Artifact Creature — Insect {1}, 1/1 (Time Spiral, S82 OLD gap
// batch d093, #5596):
//
//	"Flying
//	 This creature doesn't untap during your untap step.
//	 At the beginning of your upkeep, you may pay {1}. If you do, untap this
//	 creature."
//
// Brass Man's untap-step restriction and upkeep "you may pay {1}" (the shared
// OldD093UpkeepMayPayToUntap), with flying. The trigger goes on the stack
// whether or not the Gnat is tapped, as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "7f6ddfa2-31ba-4cb7-83e7-1f099e3e8dc3",
		Name:                  "Brass Gnat",
		Completeness:          effects.CompletenessFull,
		PrintedKeywords:       []string{"flying"},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.DoesntUntapDuringYourUntapStep()},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Brass Gnat — you may pay {1} to untap it", effects.OldD093UpkeepMayPayToUntap("Brass Gnat")),
		},
	})
}

package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arena of the Ancients — Artifact {3} (Legends, S82 OLD batch 882, #5639):
//
//	"Legendary creatures don't untap during their controllers' untap steps.
//	 When this artifact enters, tap all legendary creatures."
//
// Mudslide's untap-step restriction over every legendary creature on the
// battlefield, whoever controls it (CR 502.3), and an enters trigger that taps
// each legendary creature as it resolves, read through the layers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "12584f75-77c1-4b6b-ae9d-1882792b6b94",
		Name:                  "Arena of the Ancients",
		Completeness:          effects.CompletenessFull,
		UntapStepRestrictions: []game.UntapStepRestriction{effects.DoesntUntapDuringTheirControllersUntapSteps(effects.And(effects.Creature(), effects.Legendary()))},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Arena of the Ancients — tap all legendary creatures", effects.OldB882TapAllLegendaryCreatures),
		},
	})
}

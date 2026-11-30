package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mold Demon — Creature — Fungus Demon {5}{B}{B}, 6/6 (Legends, S82 OLD batch 882, #5639):
//
//	"When this creature enters, sacrifice it unless you sacrifice two Swamps."
//
// Rathi Dragon's tax over Swamps: with fewer than two the Demon is sacrificed
// outright; otherwise its controller chooses between the two Swamps and the
// Demon. Both sacrifices are real choices, so the step cannot pass unanswered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7ce9513e-50f3-4d36-889b-b180a8a16252",
		Name:         "Mold Demon",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Mold Demon — sacrifice it unless you sacrifice two Swamps",
				effects.OldB882SacrificeThisUnlessYouSacrificeTwoSwamps("Mold Demon")),
		},
	})
}

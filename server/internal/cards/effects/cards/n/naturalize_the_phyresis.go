package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Naturalize the Phyresis — Enchantment {1}{G} (Unknown Event playtest, gap7 f064,
// #6479):
//
//	"Poison Tolerance +1 (It takes an additional poison counter for you to lose the
//	 game to poison.)
//	 When Naturalize the Phyresis enters the battlefield, destroy target artifact or
//	 enchantment an opponent controls."
//
// Burn the Phyresis's Poison Tolerance (Spec.PoisonTolerance) and an enters trigger
// that destroys what the controller's opponents control, chosen as the trigger goes
// on the stack and checked again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "62a3df15-cea3-4e6f-b215-44b2d3028a79",
		Name:            "Naturalize the Phyresis",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{EntersDestroys: "artifact,enchantment"}, // #7716
		PoisonTolerance: 1,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Naturalize the Phyresis — destroy target artifact or enchantment an opponent controls", effects.DestroyFirstLegalTarget),
				effects.TargetPermanent("target artifact or enchantment an opponent controls", effects.Or(effects.Artifact(), effects.Enchantment()), effects.OpponentControls())),
		},
	})
}

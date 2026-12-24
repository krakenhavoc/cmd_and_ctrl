package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aven Cloudchaser — Creature — Bird Soldier {3}{W} 2/2 (Eighth Edition, #5607):
//
//	"Flying
//	 When this creature enters, destroy target enchantment."
//
// Monk Realist's trigger: the target is mandatory and chosen as the trigger
// goes on the stack (CR 603.3d), any player's enchantment. With no
// enchantment on the battlefield the trigger is removed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "48bda7dd-d023-41e8-8c28-e0cfda0d07ca",
		Name:            "Aven Cloudchaser",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{EntersDestroys: "enchantment"}, // #7716
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Aven Cloudchaser — destroy target enchantment", effects.DestroyFirstLegalCardTarget),
				effects.TargetPermanent("target enchantment", effects.Enchantment())),
		},
	})
}

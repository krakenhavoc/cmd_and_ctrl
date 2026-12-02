package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Custody Battle — Enchantment — Aura {1}{R} (Onslaught, #5610):
//
//	"Enchant creature
//	 Enchanted creature has "At the beginning of your upkeep, target opponent
//	 gains control of this creature unless you sacrifice a land.""
//
// A layer-6 grant of a bundle carrying the upkeep trigger, as Bewitching
// Leechcraft grants its untap replacement: the trigger is the creature's own, so
// "you" is the creature's controller, the target opponent is chosen as it goes
// on the stack, and the grant ends when the Aura does. The tax is a choice
// asked as it resolves (Bog Elemental's land sacrifice shape): sacrifice a land
// of your choice, or the opponent takes the creature for good (CR 611.2a). With
// no land to sacrifice the opponent takes it.
//
// No simplification.
func init() {
	const grant = "custody-battle/upkeep-control-tax"
	effects.Register(effects.Spec{
		OracleID:     "9a9664d7-2299-43dc-89b6-d74fe69e0e4a",
		Name:         "Custody Battle",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Triggered: []game.TriggeredAbility{
				effects.Targeting(
					effects.AtYourUpkeep("Custody Battle — target opponent gains control of this creature unless you sacrifice a land",
						effects.OldD040SacrificeALandOrOpponentGainsControl("Custody Battle")),
					effects.TargetPlayer("target opponent", effects.Opponent())),
			},
			Text: "At the beginning of your upkeep, target opponent gains control of this creature unless you sacrifice a land.",
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
	})
}

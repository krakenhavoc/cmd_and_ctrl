package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const plumesOfPeaceForecast = "Forecast — {W}{U}, Reveal this card from your hand: Tap target creature."

// Plumes of Peace — Enchantment — Aura {1}{W}{U} (Dissension, S82 gap batch
// d073, #5598):
//
//	"Enchant creature
//	 Enchanted creature doesn't untap during its controller's untap step.
//	 Forecast — {W}{U}, Reveal this card from your hand: Tap target
//	 creature. (Activate only during your upkeep and only once each turn.)"
//
// Bonds of Quicksilver's untap lock, and Piercing Rays's forecast (CR 702.57a)
// tapping any creature, tapped or not.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "5526dcae-90e8-4102-808d-56c89027898c",
		Name:                  "Plumes of Peace",
		Completeness:          effects.CompletenessFull,
		Targets:               effects.EnchantCreature(),
		Purpose:               game.Purpose{Aura: game.AuraHarm},
		UntapStepRestrictions: []game.UntapStepRestriction{effects.EnchantedDoesntUntap()},
		Activated: []effects.ActivatedAbility{{
			Label:     plumesOfPeaceForecast,
			Zones:     []game.ZoneKind{game.ZoneHand},
			Cost:      effects.Plus(effects.ManaCost("{W}{U}"), game.AbilityCost{RevealThis: true}),
			Targets:   effects.TargetCreature("target creature"),
			Condition: effects.AllConditions(effects.DuringYourUpkeep(), effects.OncePerTurnActivation(plumesOfPeaceForecast)),
			Effect:    effects.TapChosenPermanent,
		}},
	})
}

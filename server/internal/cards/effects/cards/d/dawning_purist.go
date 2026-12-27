package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dawning Purist — Creature — Human Cleric {2}{W}, 2/2 (Onslaught):
//
//	"Whenever this creature deals combat damage to a player, you may
//	 destroy target enchantment that player controls.
//	 Morph {1}{W}"
//
// Trygon Predator's shape with the one type: the trigger watches this
// creature's combat damage to a player, the target is an enchantment that
// player controls, and the destroy is the controller's choice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "9e55cde0-16e6-4d32-8a37-1ef3dc812971",
		Name:             "Dawning Purist",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{W}")},
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{CombatOnly: true},
			Key:         "Dawning Purist — destroy an enchantment that player controls",
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Source == source.InstanceID && effects.CombatDamageToPlayerBy(ev, source.Controller, g)
			},
			OptionalPrompt: &game.TriggerOptionalPrompt{
				Question: "Dawning Purist — destroy an enchantment that player controls?",
			},
			Targets: effects.ControlledByThatPlayer(effects.TargetPermanent("target enchantment that player controls", effects.Enchantment())),
			Effect:  effects.DestroyFirstLegalTarget,
		}},
	})
}

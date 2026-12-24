package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lavamancer's Skill — Enchantment — Aura {1}{R} (Onslaught, S82 gap batch d046,
// #5610):
//
//	"Enchant creature
//	 Enchanted creature has "{T}: This creature deals 1 damage to target creature."
//	 As long as enchanted creature is a Wizard, it has "{T}: This creature deals 2
//	 damage to target creature.""
//
// Two granted activated abilities (Predatory Urge's shape, ADR 0093). The first is
// always granted; the second is granted by a layer 6 static that also asks whether
// the enchanted creature is a Wizard, re-read every layer pass, so it comes and
// goes with the creature's types and a Wizard has both. Each is activated by the
// creature's controller and the creature is the damage source.
//
// No simplification.
func init() {
	const one, two = "lavamancers-skill/tap-1-damage", "lavamancers-skill/tap-2-damage-wizard"
	effects.Register(effects.Spec{
		OracleID:     "e7819a6d-a518-4400-8e30-2a528878fd8a",
		Name:         "Lavamancer's Skill",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{
			{
				Key: one,
				Activated: []effects.ActivatedAbility{{
					Label:   "{T}: This creature deals 1 damage to target creature.",
					Purpose: effects.WithRiders(effects.ForTargets(effects.DamageToTarget(0, 1)), game.Purpose{Answers: game.AnswerRemove}),
					Cost:    effects.TapCost(),
					Targets: effects.TargetCreature("target creature"),
					Effect:  effects.DealDamageToTheTarget(1),
				}},
				Text: "{T}: This creature deals 1 damage to target creature.",
			},
			{
				Key: two,
				Activated: []effects.ActivatedAbility{{
					Label:   "{T}: This creature deals 2 damage to target creature.",
					Purpose: effects.WithRiders(effects.ForTargets(effects.DamageToTarget(0, 2)), game.Purpose{Answers: game.AnswerRemove}),
					Cost:    effects.TapCost(),
					Targets: effects.TargetCreature("target creature"),
					Effect:  effects.DealDamageToTheTarget(2),
				}},
				Text: "{T}: This creature deals 2 damage to target creature.",
			},
		},
		Static: []game.StaticAbility{
			effects.GrantAbilitiesToAttached(one),
			effects.GrantAbilities(func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.AttachedToSource(target, g, source) && target.HasSubtypeWord("Wizard")
			}, two),
		},
	})
}

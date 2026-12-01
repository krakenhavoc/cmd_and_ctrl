package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Valleymaker — Creature — Giant Shaman {5}{R/G}, 5/5 (Shadowmoor,
// #5591):
//
//	"{T}, Sacrifice a Mountain: This creature deals 3 damage to target
//	 creature.
//	 {T}, Sacrifice a Forest: Choose a player. That player adds
//	 {G}{G}{G}."
//
// The first is Arms Dealer's shape with a {T} and a Mountain; the damage
// is dealt by Valleymaker as it last existed (CR 608.2h). The second is a
// mana ability (CR 605.1a: choosing a player is not targeting) whose
// {G}{G}{G} goes to the player the activator names, as it is activated
// (CR 605.3b; #5458, S82, game.ManaAbilityShape.ChosenPlayerAdds). Any
// Forest the activator controls may be sacrificed, Orcish Lumberjack's
// cost. A tap on a creature: summoning sickness applies to both.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "57098671-016e-4adb-ba7d-ab2dd2bc34e3",
		Name:         "Valleymaker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice a Mountain: This creature deals 3 damage to target creature.",
			Cost:    game.AbilityCost{Tap: true, SacrificeOther: effects.SacrificeSpec("a Mountain", effects.HasSubtype("Mountain"))},
			Targets: effects.TargetCreature("target creature"),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 3)),
			Effect:  effects.DamageToFirstTarget(3),
		}},
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{
				Tap:            true,
				SacrificeOther: effects.B27SacrificeAForest(),
			},
			Produced:         "{G}{G}{G}",
			Label:            "{T}, Sacrifice a Forest: Choose a player. That player adds {G}{G}{G}",
			ChosenPlayerAdds: true,
			Answers:          game.AnswerValue,
		}},
	})
}

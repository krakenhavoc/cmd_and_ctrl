package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Equinox — Enchantment — Aura {W} (Legends, S82 OLD batch 869):
//
//	"Enchant land
//	 Enchanted land has '{T}: Counter target spell if it would destroy a land
//	 you control.'"
//
// The ability is the land's own (ADR 0228, #6225): the target is any spell and
// the condition is read as the ability resolves, by playing the spell's
// resolution out on a copy of the game. "You" is the land's controller.
//
// No simplification.
func init() {
	const grant = "equinox/counter"
	const text = "{T}: Counter target spell if it would destroy a land you control."
	effects.Register(effects.Spec{
		OracleID:     "0fa2cb01-476e-4e82-94e6-9639e53a7743",
		Name:         "Equinox",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
				Cost:    effects.TapCost(),
				Targets: effects.TargetSpell("target spell"),
				Effect:  effects.CounterTargetSpellIfItWouldDestroyALandYouControl,
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
	})
}

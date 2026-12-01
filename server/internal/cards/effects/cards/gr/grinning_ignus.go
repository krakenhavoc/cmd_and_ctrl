package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Grinning Ignus — Creature — Elemental {2}{R} 2/2 (Strixhaven: School of Mages, S82 older-set gap c005, #5502):
//
//	"{R}, Return this creature to its owner's hand: Add {C}{C}{R}. Activate
//	 only as a sorcery."
//
// It adds mana and targets nothing, so it is a mana ability (CR 605.1a) and never
// uses the stack. The new seam is the cost: game.ManaAbilityShape.ReturnSelf
// returns the source to its owner's hand as part of the activation (CR 602.2b,
// the AbilityCost.ReturnSelf payer), after the {R} is paid. "As a sorcery" is a
// Condition (OnlyAsASorcery): a main phase of your turn with the stack empty, so
// the mana can never fund a spell that is already on the stack.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eca27964-accc-46cc-8aff-a06183e61e9c",
		Name:         "Grinning Ignus",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:      effects.ManaAbilityCost{Mana: "{R}", ReturnSelf: true},
			Produced:  "{C}{C}{R}",
			Label:     "{R}, Return this creature to its owner's hand: Add {C}{C}{R}. Activate only as a sorcery.",
			Condition: effects.OnlyAsASorcery(),
		}},
	})
}

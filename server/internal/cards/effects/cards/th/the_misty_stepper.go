package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Misty Stepper — Legendary Creature — Human Wizard {4}{U}, 2/2
// (Unknown Event, S82 GAP9 h019, S9-10, #6479):
//
//	"You may have The Misty Stepper enter as a copy of a creature you
//	 control, except its name is The Misty Stepper and it has its other
//	 abilities.
//	 The Misty Stepper can't be blocked.
//	 Spells you cast have split second. (As long as that spell is on the
//	 stack, players can't cast spells or activate abilities that aren't
//	 mana abilities.)"
//
// Sakashima of a Thousand Faces' shape (ADR 0043, CR 707.9a): the copy
// keeps the name The Misty Stepper (CR 707.9b) and carries "its other
// abilities" as one ability grant in its copiable values, so a copy of
// the copy has them too. The grant's split second is the
// game.SplitSecondGrant a copy-grant bundle carries (S9-10), read live
// off the battlefield (CR 611.3a); "spells you cast" is the caster, and a
// copy of a spell was not cast (CR 707.10).
//
// No simplification.
const mistyStepperGrant = "the-misty-stepper/other-abilities"

func mistyStepperSplitSecond() game.SplitSecondGrant {
	return game.SplitSecondGrant{
		YouCast: true,
		Label:   "Spells you cast have split second.",
	}
}

func init() {
	effects.Register(effects.Spec{
		OracleID:          "e875898b-a6cf-437b-970b-457fc8620c6a",
		Name:              "The Misty Stepper",
		Completeness:      effects.CompletenessFull,
		Static:            []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
		SplitSecondGrants: []game.SplitSecondGrant{mistyStepperSplitSecond()},
		Grants: []effects.AbilityGrant{{
			Key:               mistyStepperGrant,
			Text:              "The Misty Stepper can't be blocked. Spells you cast have split second.",
			Static:            []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
			SplitSecondGrants: []game.SplitSecondGrant{mistyStepperSplitSecond()},
		}},
		Replacements: []game.ReplacementEffect{
			effects.EntersAsCopyOf(
				"The Misty Stepper",
				func(g *game.Game, controller uuid.UUID, self uuid.UUID) []uuid.UUID {
					return effects.CopyCandidates(g, self, func(c game.Card) bool {
						return c.IsCreature() && c.Controller == controller
					})
				},
				func(_ *game.ReplacementEvent, v *game.PrintedValues, _ *game.Game, _ *game.Card) {
					v.SetName("The Misty Stepper")
					v.GrantAbility(mistyStepperGrant)
				},
			),
		},
	})
}

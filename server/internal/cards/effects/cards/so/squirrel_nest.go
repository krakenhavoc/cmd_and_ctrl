package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Squirrel Nest — Enchantment — Aura {1}{G}{G}:
//
//	"Enchant land
//	 Enchanted land has "{T}: Create a 1/1 green Squirrel creature
//	 token.""
//
// A granted ACTIVATED ability on a land (ADR 0093). The land's
// controller activates it and gets the Squirrel — which is not always
// the Aura's controller: a Nest on an opponent's land feeds the
// opponent.
//
// No simplification.
const squirrelNestGrant = "squirrel-nest/make-a-squirrel"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "2d584333-b25e-4291-a2c9-80c6d9f8732a",
		Name:         "Squirrel Nest",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: squirrelNestGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: Create a 1/1 green Squirrel creature token",
				Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
				Cost:    effects.TapCost(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.CreateToken{
						Controller: item.Controller,
						Template:   effects.TokenCard("1/1 green Squirrel"),
						N:          1,
					}.Apply(effects.NewContext(g, item))
				},
			}},
			Text: "{T}: Create a 1/1 green Squirrel creature token.",
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(squirrelNestGrant)},
	})
}

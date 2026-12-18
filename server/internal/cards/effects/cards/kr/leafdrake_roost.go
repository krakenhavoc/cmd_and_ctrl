package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const leafdrakeRoostGrant = "leafdrake-roost/make-a-drake"

// Leafdrake Roost — Enchantment — Aura {3}{G}{U} (Commander 2013, S82 gap batch
// c016, #5560):
//
//	"Enchant land
//	 Enchanted land has "{G}{U}, {T}: Create a 2/2 green and blue Drake creature
//	 token with flying.""
//
// Squirrel Nest's granted activated ability on a land (ADR 0093): the land's
// controller activates it, pays {G}{U} and taps the land, and gets the Drake,
// which is not always the Aura's controller. The grant follows the attachment
// and ends the moment the Aura falls off.
//
// No simplification.
func init() {
	const text = "{G}{U}, {T}: Create a 2/2 green and blue Drake creature token with flying."
	effects.Register(effects.Spec{
		OracleID:     "b5ff42a1-1ac4-472b-8479-5e3749845305",
		Name:         "Leafdrake Roost",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: leafdrakeRoostGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
				Cost:    effects.Plus(effects.ManaCost("{G}{U}"), effects.TapCost()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.CreateToken{
						Controller: item.Controller,
						Template:   effects.TokenCard("2/2 green and blue Drake with flying"),
						N:          1,
					}.Apply(effects.NewContext(g, item))
				},
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(leafdrakeRoostGrant)},
	})
}

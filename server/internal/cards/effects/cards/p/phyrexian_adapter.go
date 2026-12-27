package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phyrexian Adapter — Creature — Phyrexian Wizard {1}{U}, 1/3 (Unknown Event,
// S82 gap7 f065, #6479):
//
//	"Flying
//	 All Incubator tokens you control become Food, Blood, Clue, Treasure, and
//	 Powerstone in addition to their other types, and have the respective
//	 abilities of those tokens."
//
// Two statics on the same set of permanents: a layer-4 subtype add (CR 205.1b)
// and a layer-6 grant of one bundle carrying the five tokens' printed
// abilities. Each is read live, so the set is "Incubator tokens you control"
// at every pass: a token that has transformed is a Phyrexian Token, no longer
// an Incubator, and loses both. Blood's discard is a real cost here, which the
// catalog Blood token does not yet model.
//
// No simplification.
func init() {
	const bundle = "phyrexian-adapter/incubator-token-abilities"
	incubatorTokens := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsToken() && target.Controller == source.Controller && target.HasSubtype("Incubator")
	}
	effects.Register(effects.Spec{
		OracleID:        "5d86c92f-5d52-43de-92b4-3040db598efc",
		Name:            "Phyrexian Adapter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Grants: []effects.AbilityGrant{{
			Key: bundle,
			Text: "{T}, Sacrifice this token: Add one mana of any color. {T}: Add {C}. This mana can't be spent to cast a nonartifact spell. " +
				"{2}, {T}, Sacrifice this token: You gain 3 life. {2}, Sacrifice this token: Draw a card. " +
				"{1}, {T}, Discard a card, Sacrifice this token: Draw a card.",
			Mana: []effects.ManaAbility{
				{Cost: effects.ManaAbilityCost{Tap: true, Sacrifice: true}, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color"},
				{Cost: effects.ManaAbilityCost{Tap: true}, Produced: "{C}", Label: "{T}: Add {C} (can't be spent to cast a nonartifact spell)",
					Restrictions: []string{effects.ManaRestrictNotNonartifactSpell}},
			},
			Activated: []effects.ActivatedAbility{
				{
					Label:   "{2}, {T}, Sacrifice this artifact: You gain 3 life",
					Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 3},
					Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
					Effect: func(g *game.Game, item *game.StackItem) error {
						return effects.GainLife{Player: item.Controller, Amount: 3}.Apply(effects.NewContext(g, item))
					},
				},
				{
					Label:   "{2}, Sacrifice this artifact: Draw a card",
					Purpose: game.Purpose{Answers: game.AnswerValue},
					Cost:    effects.Plus(effects.ManaCost("{2}"), effects.SacrificeThis()),
					Effect: func(g *game.Game, item *game.StackItem) error {
						return effects.DrawCards{Player: item.Controller, N: 1}.Apply(effects.NewContext(g, item))
					},
				},
				{
					Label:   "{1}, {T}, Discard a card, Sacrifice this artifact: Draw a card",
					Purpose: game.Purpose{Answers: game.AnswerValue},
					Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost(), effects.DiscardACard(), effects.SacrificeThis()),
					Effect: func(g *game.Game, item *game.StackItem) error {
						return effects.DrawCards{Player: item.Controller, N: 1}.Apply(effects.NewContext(g, item))
					},
				},
			},
		}},
		Static: []game.StaticAbility{
			{
				Label:     "All Incubator tokens you control become Food, Blood, Clue, Treasure, and Powerstone in addition to their other types, and have the respective abilities of those tokens.",
				Layer:     game.Layer4Type,
				AppliesTo: incubatorTokens,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					if !effects.EotHasType(c.Types, "Artifact") {
						return
					}
					for _, sub := range []string{"Food", "Blood", "Clue", "Treasure", "Powerstone"} {
						if !effects.EotHasType(c.Subtypes, sub) {
							c.Subtypes = append(append([]string(nil), c.Subtypes...), sub)
						}
					}
				},
			},
			effects.ContinuesFromEarlierLayer(effects.GrantAbilities(incubatorTokens, bundle)),
		},
	})
}

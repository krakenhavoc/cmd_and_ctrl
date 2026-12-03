package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Juzam Master — Legendary Creature — Human Wizard {2}{B}{B}, 4/5
// (Unknown Event, S82 gap7 batch f074, #6479):
//
//	"Creatures you control get +1/+0 and have "At the beginning of your
//	 upkeep, this creature deals 1 damage to you.""
//
// A layer-7c pump and a layer-6 granted triggered ability (ADR 0093, Plague
// Sliver's shape) on every creature its controller controls, itself
// included. "You" is the controller of the creature that has the ability, so
// a creature that changes hands hurts its new controller in their upkeep.
//
// No simplification.
func init() {
	const key = "the-juzam-master/upkeep"
	you := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.Controller == source.Controller
	}
	effects.Register(effects.Spec{
		OracleID:     "06d0cb93-82ea-4868-bfd4-3e2835dcd94e",
		Name:         "The Juzam Master",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.AtYourUpkeep("The Juzam Master — this creature deals 1 damage to you", effects.Do(effects.DamageController{N: 1})),
			},
			Text: "At the beginning of your upkeep, this creature deals 1 damage to you.",
		}},
		Static: []game.StaticAbility{
			{
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				Label:     "Creatures you control get +1/+0.",
				AppliesTo: you,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power++
				},
			},
			effects.GrantAbilities(you, key),
		},
	})
}

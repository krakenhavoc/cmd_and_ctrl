package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Belligerent and Useless Island — Legendary Artifact Land — Vehicle
// Island 2/2 (Unknown Event, S82 gap7 f072, #6479):
//
//	"({T}: Add {U}.)
//	 The Belligerent and Useless Island enter the battlefield tapped.
//	 When The Belligerent and Useless Island deal combat damage to a player or
//	 battle, draw a card, then discard a card.
//	 Crew 2"
//
// The Island subtype brings the {U} ability; the rest is Balamb Garden,
// Airborne's crew (the land is already an artifact), a self entry replacement
// and Bilbo's combat-damage-to-a-player-or-battle condition on a loot.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3765004c-2146-49fa-b556-ba216302599b",
		Name:         "The Belligerent and Useless Island",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayerOrBattle,
				"The Belligerent and Useless Island — draw a card, then discard a card",
				func(g *game.Game, item *game.StackItem) error { return effects.LootOne(g, item, 1) }),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 2",
			Cost:    effects.CrewCost(2),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("The Belligerent and Useless Island"),
		}},
	})
}

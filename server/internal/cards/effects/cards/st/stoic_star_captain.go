package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stoic Star-Captain — Creature — Human Pilot {1}{W}, 2/3 (Alchemy: Edge of
// Eternities, S82 GAP7 batch f108, #6479):
//
//	"Each creature you control crews Vehicles and stations permanents as
//	 though its power were 2 greater.
//	 Exhaust — {1}{W}: Seek a Spacecraft card."
//
// The static is a layer-6 cost-power rule on every creature its controller
// controls, itself included: 2 more for crewing (CR 702.122) and for
// stationing Spacecraft and any permanent (CR 702.184). The exhaust ability
// is once per object (CR 702.177); its seek (seek.go, seam S7-03) finds one
// Spacecraft card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b842f058-ff01-45a0-ae23-51bbb2ed2d93",
		Name:         "Stoic Star-Captain",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Layer: game.Layer6Ability,
			Label: "Each creature you control crews Vehicles and stations permanents as though its power were 2 greater.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.Controller == source.Controller && target.IsCreature()
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.CostPower = append(c.CostPower, game.CostPowerRule{
					Uses:  game.CostPowerCrew | game.CostPowerStation | game.CostPowerStationAny,
					Bonus: 2,
				})
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "Exhaust — {1}{W}: Seek a Spacecraft card.",
			Purpose: game.Purpose{Tutors: 1, Answers: game.AnswerValue},
			Exhaust: true,
			Cost:    effects.ManaCost("{1}{W}"),
			Effect:  effects.Do(effects.Seek{N: 1, Match: func(c game.Card) bool { return c.HasSubtypeWord("Spacecraft") }}),
		}},
	})
}

package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ravenous Baloth — Creature — Beast {2}{G}{G} 4/4 (Jumpstart, S82 older-set gap c007, #5510):
//
//	"Sacrifice a Beast: You gain 4 life."
//
// Mogg Raider's sacrifice of a creature of a type: any Beast you control, the
// Baloth itself included. The cost is paid at activation, and the life is gained
// as the ability resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ee771e66-72f8-480f-9920-92c68ab93c3b",
		Name:         "Ravenous Baloth",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice a Beast: You gain 4 life.",
			Purpose: game.Purpose{LifeGain: 4, Answers: game.AnswerSacOutlet},
			Cost:    game.AbilityCost{SacrificeOther: effects.SacrificeSpec("a Beast", effects.OfCreatureType("Beast"))},
			Effect:  effects.Do(effects.GainLife{Amount: 4}),
		}},
	})
}

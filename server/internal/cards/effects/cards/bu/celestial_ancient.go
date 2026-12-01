package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Celestial Ancient — Creature — Elemental {3}{W}{W}, 3/3 (Commander 2015, S82
// gap batch c012, #5546):
//
//	"Flying
//	 Whenever you cast an enchantment spell, put a +1/+1 counter on each
//	 creature you control."
//
// One trigger per enchantment spell you cast (CR 603.2c); the creatures are
// those you control as it resolves, the Ancient included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "41797e0c-94bb-42a1-81ed-ed8c6af79e80",
		Name:            "Celestial Ancient",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.YouCast(effects.Enchantment()),
				"Celestial Ancient — put a +1/+1 counter on each creature you control",
				func(g *game.Game, item *game.StackItem) error {
					return effects.B11PutCounterOnEachCreatureYouControl(g, item)
				}),
		},
	})
}

package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skirk Fire Marshal — Creature — Goblin {3}{R}{R}, 2/2 (Onslaught, S82, #5610):
//
//	"Protection from red
//	 Tap five untapped Goblins you control: This creature deals 10 damage to
//	 each creature and each player."
//
// Protection from red is printed data. The cost taps five untapped Goblins
// (TapNUntapped; the Marshal may be one of them, it has no {T}), and the
// damage is Cave-In's body at ten: one instance from the Marshal to every
// creature and every player, the controller included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "87105cdf-c28e-4fd9-83d0-0fef1704b174",
		Name:            "Skirk Fire Marshal",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from red"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap five untapped Goblins you control: This creature deals 10 damage to each creature and each player.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 10}},
			Cost:    effects.TapNUntapped(5, "five untapped Goblins you control", "Goblin"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.B23DamageEachCreatureAndEachPlayer(effects.NewContext(g, item), 10)
			},
		}},
	})
}

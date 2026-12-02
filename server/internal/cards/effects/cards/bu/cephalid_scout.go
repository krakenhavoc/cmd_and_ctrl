package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cephalid Scout — Creature — Octopus Wizard Scout {1}{U}, 1/1 (Odyssey, S82 gap
// batch d011, #5613):
//
//	"Flying
//	 {2}{U}, Sacrifice a land: Draw a card."
//
// The land is sacrificed as a cost (CR 602.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0ee042ce-7cb2-47a8-9a48-6ffc07ba07b3",
		Name:            "Cephalid Scout",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{U}, Sacrifice a land: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerSacOutlet},
			Cost:    effects.Plus(effects.ManaCost("{2}{U}"), effects.B08SacrificeALand()),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}

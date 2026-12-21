package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wall of Mulch — Creature — Wall {1}{G}, 0/4 (Magic 2015, S82 gap batch c015, #5556):
//
//	"Defender
//	 {G}, Sacrifice a Wall: Draw a card."
//
// Defender rides PrintedKeywords. The Wall is sacrificed as a cost (any Wall
// its controller controls, itself included), so a response cannot stop the draw
// by removing it; the draw is a plain draw of one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "afd2141f-1b0f-46b5-b1ac-aa28982d16c0",
		Name:            "Wall of Mulch",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}, Sacrifice a Wall: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerSacOutlet},
			Cost:    effects.Plus(effects.ManaCost("{G}"), effects.SacrificeN(1, "a Wall", effects.HasSubtype("Wall"))),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}

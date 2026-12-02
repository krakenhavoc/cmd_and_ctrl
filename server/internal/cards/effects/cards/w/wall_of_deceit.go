package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wall of Deceit — Creature — Wall {1}{U}, 0/5 (Legions, #5609):
//
//	"Defender
//	 {3}: Turn this creature face down.
//	 Morph {U}"
//
// Defender is a printed keyword and morph the shared constructor. The
// activated ability is Backslide's turn-face-down on the Wall itself (CR 708.2a):
// it becomes a 2/2 with no text, and the morph keyword (CR 702.37e, CR 708.7)
// lets it turn face up again for {U}. A Wall already face down has no text, so
// it has no such ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "73714a40-5e8d-4aea-87fe-5aa0db53d6ff",
		Name:             "Wall of Deceit",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"defender"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{U}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Turn this creature face down.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{3}"),
			Effect:  effects.OldD038TurnThisFaceDown,
		}},
	})
}

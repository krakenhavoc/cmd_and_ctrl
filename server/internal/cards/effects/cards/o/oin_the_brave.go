package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Óin the Brave — Legendary Creature — Dwarf Warrior {1}{R}, 1/3:
//
//	"Storied (If you control three or more artifacts, legendaries,
//	 and/or Sagas, you have an enduring story for the rest of the game.)
//	 As long as you have an enduring story, Óin gets +1/+0 and has haste.
//	 {1}, {T}, Discard a card: Draw a card."
//
// Storied is the engine's (CR 702.195a). The haste is a layer-6 grant
// read by the layer pass, so an Óin that has been under your control
// since your turn began is unaffected and one that just arrived can tap
// for its own ability once the story is told (CR 302.6).
//
// No simplification. The Hobbit (#4475).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a25ba5cc-6ff8-4215-b70d-7e86e15e3c1a",
		Name:            "Óin the Brave",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordStoried},
		Static: []game.StaticAbility{
			effects.SelfPumpWhileEnduringStory(1, 0),
			effects.SelfKeywordWhileEnduringStory("haste"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, {T}, Discard a card: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost(), effects.DiscardACard()),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}

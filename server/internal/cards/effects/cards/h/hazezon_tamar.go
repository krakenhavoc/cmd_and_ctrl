package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hazezon Tamar — Legendary Creature — Human Warrior {4}{R}{G}{W}, 2/4 (Legends, S82 OLD batch 883, #5639):
//
//	"When Hazezon enters, create X 1/1 Sand Warrior creature tokens that are red,
//	 green, and white at the beginning of your next upkeep, where X is the number
//	 of lands you control at that time.
//	 When Hazezon leaves the battlefield, exile all Sand Warriors."
//
// The enters trigger schedules a delayed trigger of its controller for their
// next upkeep (CR 603.7), which counts their lands as it resolves; it still
// fires if Hazezon has left by then. The leaves trigger exiles every Sand
// Warrior on the battlefield, whoever controls it and however it was made.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d298df4e-7b60-4495-9773-cc81954b7dd9",
		Name:         "Hazezon Tamar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Hazezon Tamar — at the beginning of your next upkeep, create X 1/1 red, green, and white Sand Warrior creature tokens, where X is the number of lands you control then", effects.OldB883HazezonEnters),
			effects.WhenThisLeaves("Hazezon Tamar — exile all Sand Warriors", effects.OldB883ExileAllSandWarriors),
		},
	})
}

package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Battle-Mad Ronin — Creature — Human Samurai {1}{R}, 1/1 (Champions of
// Kamigawa, S82 #5603):
//
//	"Bushido 2
//	 This creature attacks each combat if able."
//
// Bushido is the shared keyword body; the requirement is AttacksEachCombat,
// judged with the other attack requirements (CR 508.1d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "39a7c52d-0b89-47c1-a376-5004c94c2e0f",
		Name:         "Battle-Mad Ronin",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.AttacksEachCombat()},
		Triggered:    []game.TriggeredAbility{effects.Bushido(2, "Battle-Mad Ronin")},
	})
}

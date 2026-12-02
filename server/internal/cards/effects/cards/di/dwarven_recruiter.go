package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dwarven Recruiter — Creature — Dwarf {2}{R}, 2/2 (Odyssey, S82 gap batch
// d013, #5613):
//
//	"When this creature enters, search your library for any number of Dwarf
//	 cards, reveal them, then shuffle and put those cards on top in any order."
//
// Goblin Recruiter's search (Congregation at Dawn with no limit) for Dwarves:
// every Dwarf card in the library may be taken, revealed, the library shuffled
// and the found cards put on top, then the controller arranges them. A search
// with a stated quality may find fewer, or none (CR 701.23b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d047a819-5196-4a16-8d67-a4edaf6fdef0",
		Name:         "Dwarven Recruiter",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Triggered:    []game.TriggeredAbility{effects.OldD013RecruiterEnters("Dwarven Recruiter", "Dwarf")},
	})
}

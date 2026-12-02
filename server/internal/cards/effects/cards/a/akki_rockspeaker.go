package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Akki Rockspeaker — Creature — Goblin Shaman {1}{R}, 1/1 (Champions of
// Kamigawa, S82 #5603):
//
//	"When this creature enters, add {R}."
//
// A triggered ability that adds mana, not a mana ability (CR 605.1b: it
// triggers from an entry, not from a mana ability's resolution), so it goes
// on the stack and the mana is added as it resolves, as Priest of Gix's is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01cd52f9-7fac-4396-bec7-d06bf683e011",
		Name:         "Akki Rockspeaker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Akki Rockspeaker — add {R}", effects.Do(effects.AddMana{Produced: "{R}"})),
		},
	})
}

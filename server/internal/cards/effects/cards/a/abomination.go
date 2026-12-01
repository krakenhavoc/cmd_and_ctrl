package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Abomination — Creature — Horror {3}{B}{B}, 2/6 (Legends, S82 OLD batch 878,
// #5639):
//
//	"Whenever this creature blocks or becomes blocked by a green or white
//	 creature, destroy that creature at end of combat."
//
// Rock Basilisk's block-pair trigger with a colour test on the other creature as
// it stands (green or white, read through the Abomination's own text): the
// destruction is scheduled for the beginning of the end of combat step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2c57c4e9-0a46-45d6-92db-9203fb722b60",
		Name:         "Abomination",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.S82OldB810DestroyBlockPairFoeAtEndOfCombat("Abomination — destroy that creature at end of combat",
				func(foe game.Card) bool { return foe.HasColorWord("G") || foe.HasColorWord("W") }),
		},
	})
}

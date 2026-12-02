package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tangle Asp — Creature — Snake {1}{G}, 1/2 (Fifth Dawn, #5604):
//
//	"Whenever this creature blocks or becomes blocked by a creature, destroy
//	 that creature at end of combat."
//
// Rock Basilisk's block-pair trigger with no exception: one trigger per pair,
// the other creature recorded as the object it was (CR 400.7) and destroyed
// at the beginning of the end of combat step if it is still that creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b9ea2e9c-a83b-40dd-ad52-b16d65989ba3",
		Name:         "Tangle Asp",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.S82OldB810DestroyBlockPairFoeAtEndOfCombat("Tangle Asp — destroy that creature at end of combat",
				func(game.Card) bool { return true }),
		},
	})
}

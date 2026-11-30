package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Infernal Medusa — Creature — Gorgon {3}{B}{B}, 2/4 (Legends, S82 OLD batch 878,
// #5639):
//
//	"Whenever this creature blocks a creature, destroy that creature at end of
//	 combat.
//	 Whenever this creature becomes blocked by a non-Wall creature, destroy that
//	 creature at end of combat."
//
// Two printed abilities, two triggers, each one role of the block pair (CR
// 509.3b, 509.3d): the first when the Medusa is the blocker (any creature it
// blocks), the second when she is the attacker and the blocker is not a Wall as
// it stands. Both record the other creature as the object it was and schedule
// its destruction for the beginning of the end of combat step (Rock Basilisk).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2cf5ce1f-d5f6-44cd-96e5-87d990d7e770",
		Name:         "Infernal Medusa",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldB878DestroyFoeAtEndOfCombat("Infernal Medusa — destroy the creature it blocks at end of combat", true,
				func(game.Card) bool { return true }),
			effects.OldB878DestroyFoeAtEndOfCombat("Infernal Medusa — destroy the non-Wall creature blocking it at end of combat", false,
				func(foe game.Card) bool { return !foe.HasSubtypeWord("Wall") }),
		},
	})
}

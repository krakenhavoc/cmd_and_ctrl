package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cockatrice — Creature — Cockatrice {3}{G}{G}, 2/4 (Limited Edition Alpha,
// S82 OLD batch 901, #5642):
//
//	"Flying
//	 Whenever this creature blocks or becomes blocked by a non-Wall creature,
//	 destroy that creature at end of combat."
//
// Rock Basilisk's block-pair trigger and delayed destruction.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "af354337-424c-4c7e-8ca5-6149261368d2",
		Name:            "Cockatrice",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.S82OldB810DestroyBlockPairFoeAtEndOfCombat("Cockatrice — destroy that creature at end of combat",
				func(foe game.Card) bool { return !foe.HasSubtypeWord("Wall") }),
		},
	})
}

package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Screeching Buzzard — Creature — Bird {3}{B}, 2/2 (Battlebond, S82 gap batch
// c009, #5529):
//
//	"Flying
//	 When this creature dies, each opponent discards a card."
//
// Each opponent picks their own discard (CR 701.9a); the trigger is the
// leaves-the-battlefield one for a creature that went to a graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "89acea5a-5601-4341-83a0-bde281c4bd85",
		Name:            "Screeching Buzzard",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Screeching Buzzard — each opponent discards a card", effects.EachOpponentDiscardsOne),
		},
	})
}

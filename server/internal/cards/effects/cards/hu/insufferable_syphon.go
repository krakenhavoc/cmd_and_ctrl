package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Insufferable Syphon — Artifact — Contraption (Unstable, S82 GAP7 f147,
// #6479):
//
//	"Whenever you crank this Contraption, target player discards a card."
//
// The player chooses the card to discard (CR 701.9a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a60315c7-4445-47a0-9261-06f709dc3fe3",
		Name:         "Insufferable Syphon",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Insufferable Syphon", effects.TargetPlayerDiscards(1)), effects.TargetPlayer("target player")),
		},
	})
}

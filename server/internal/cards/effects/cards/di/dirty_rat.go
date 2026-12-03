package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dirty Rat — Host Creature — Rat {1}{B}, 1/1 (Unstable, #6479 f152):
//
//	"When this creature enters, target opponent discards a card."
//
// A host (S7-09, game/augment.go): the enters trigger is its host
// ability, so an augment card combined with it gives the combined
// creature the augment's trigger condition with this effect, and the
// enters trigger itself is gone. The opponent chooses the card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "da1ec215-eb37-4b80-99aa-79a1f02dea2a",
		Name:         "Dirty Rat",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Targeting(effects.WhenThisEnters("Dirty Rat — target opponent discards a card", effects.TargetOpponentDiscards(1)),
				effects.TargetPlayer("target opponent", effects.Opponent()))),
		},
	})
}

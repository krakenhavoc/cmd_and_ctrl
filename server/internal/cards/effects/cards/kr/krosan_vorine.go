package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Krosan Vorine — Creature — Cat Beast {3}{G}, 3/2 (Legions, S82 OLD gap batch
// d034, #5609):
//
//	"Provoke (Whenever this creature attacks, you may have target creature
//	 defending player controls untap and block it if able.)
//	 This creature can't be blocked by more than one creature."
//
// Provoke is its own optional attack trigger (CR 702.39a); the block-count rule
// (CR 509.1b) is Battlefront Krushok's MaxBlockers on the Vorine itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ddb95c3a-b383-4987-ba24-72e95f8e33bf",
		Name:         "Krosan Vorine",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Provoke()},
		BlockRules:   []game.BlockRule{effects.MaxBlockers(effects.OnSelf(), 1)},
	})
}

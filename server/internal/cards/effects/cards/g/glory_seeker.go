package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Glory Seeker — Creature — Human Soldier {1}{W}, 2/2 (Duel Decks: Elspeth vs.
// Tezzeret, S82 OLD gap batch c019, #5578): a vanilla creature with no rules
// text.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "55c60b29-52c5-428c-9229-11ed0e26bd71",
		Name:         "Glory Seeker",
		Completeness: effects.CompletenessFull,
	})
}

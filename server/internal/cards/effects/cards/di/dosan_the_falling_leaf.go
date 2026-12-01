package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dosan the Falling Leaf — Legendary Creature — Human Monk {1}{G}{G}, 2/2 (Secret
// Lair Drop):
//
//	"Players can cast spells only during their own turns."
//
// City of Solitude's static, as a cast timing (PlayersCastOnlyOnTheirOwnTurns):
// every instant-speed window of a player's own turn stays open and every window
// of anybody else's is shut, for all players, Dosan's controller included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "70e4025f-41de-4b47-a590-3c922dc1e209",
		Name:         "Dosan the Falling Leaf",
		Completeness: effects.CompletenessFull,
		CastTimings:  []game.CastTimingRule{effects.PlayersCastOnlyOnTheirOwnTurns()},
	})
}

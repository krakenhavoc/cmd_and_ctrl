package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Covert Operative — Creature — Human Wizard {4}{U}, 3/2 (Legions, S82 gap batch
// d031, #5609):
//
//	"This creature can't be blocked."
//
// Aether Figment's static restriction (CR 509.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1f33eac-0f85-4f0f-8562-1737b5f6b23a",
		Name:         "Covert Operative",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
	})
}

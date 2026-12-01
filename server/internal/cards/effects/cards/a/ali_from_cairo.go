package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ali from Cairo — Creature — Human {2}{R}{R}, 0/1 (Arabian Nights, S82 OLD
// batch 892, #5641):
//
//	"Damage that would reduce your life total to less than 1 reduces it to 1
//	 instead."
//
// Sustaining Spirit's life floor (Spec.PlayerLifeFloorOne, game/life_floor.go):
// only damage is floored, and the damage is still dealt in full, so lifelink and
// "whenever you're dealt damage" see all of it; a loss of life is not floored.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:           "6517edb3-30e2-40ba-b6e4-4554b4bbb342",
		Name:               "Ali from Cairo",
		Completeness:       effects.CompletenessFull,
		PlayerLifeFloorOne: true,
	})
}

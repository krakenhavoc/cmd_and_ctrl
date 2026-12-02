package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fortune Thief — Creature — Human Rogue {4}{R}, 0/1 (Time Spiral, S82 OLD gap
// batch d095, #5596):
//
//	"Damage that would reduce your life total to less than 1 reduces it to 1
//	 instead.
//	 Morph {R}{R}"
//
// Ali from Cairo's life floor (Spec.PlayerLifeFloorOne: only damage is floored,
// and it is still dealt in full) and the shared morph cost. Face down it is a
// vanilla 2/2, so the floor applies only face up (CR 708.2a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:           "860add4f-8fe4-4441-b394-f3a48d610b90",
		Name:               "Fortune Thief",
		Completeness:       effects.CompletenessFull,
		PlayerLifeFloorOne: true,
		AlternativeCosts:   []game.AlternativeCost{effects.Morph("{R}{R}")},
	})
}

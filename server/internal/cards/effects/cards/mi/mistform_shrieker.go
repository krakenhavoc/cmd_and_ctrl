package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mistform Shrieker — Creature — Illusion {3}{U}{U}, 3/3 (Onslaught, S82 gap batch d047, #5610):
//
//	"Flying
//	 {1}: This creature becomes the creature type of your choice until end of turn.
//	 Morph {3}{U}{U}"
//
// The shared Mistform ability: as it resolves you choose any creature type and the
// creature becomes that type until end of turn (CR 205.1a, 613.1d, 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "50fe31e9-473e-4d2f-b1b5-3eef3c7bb0e6",
		Name:             "Mistform Shrieker",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}{U}{U}")},
		Activated:        []effects.ActivatedAbility{effects.MistformTypeAbility("Mistform Shrieker")},
	})
}

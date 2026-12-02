package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lumithread Field — Enchantment {1}{W} (Future Sight, S82, #5594):
//
//	"Creatures you control get +0/+1.
//	 Morph {1}{W} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)"
//
// A layer 7c anthem over the controller's creatures (Bad Moon's shape) and the
// shared morph cast; face down it is a 2/2 creature with no abilities, so the
// anthem does not apply until it is turned up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "4f7fdae1-43a8-460a-8944-54c433ac83fa",
		Name:             "Lumithread Field",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{W}")},
		Static: []game.StaticAbility{
			effects.B16Anthem(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller
			}, 0, 1),
		},
	})
}

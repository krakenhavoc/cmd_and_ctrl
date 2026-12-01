package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glory of Warfare — Enchantment {2}{R}{W} (Alara Reborn, #5586):
//
//	"During your turn, creatures you control get +2/+0.
//	 During turns other than yours, creatures you control get +0/+2."
//
// Two layer 7c statics (Vibrating Sphere's shape with the second one a
// bonus rather than a penalty), each on the controller's creatures only and
// each read against whose turn it is, so both follow the turn as it passes.
//
// No simplification.
func init() {
	yours := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && target.IsCreature()
	}
	onYourTurn := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return yours(target, g, source) && effects.IsActivePlayer(g, source.Controller)
	}
	onOtherTurns := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return yours(target, g, source) && !effects.IsActivePlayer(g, source.Controller)
	}
	plus := effects.B16Anthem(onYourTurn, 2, 0)
	plus.Label = "During your turn, creatures you control get +2/+0."
	toughness := effects.B16Anthem(onOtherTurns, 0, 2)
	toughness.Label = "During turns other than yours, creatures you control get +0/+2."
	effects.Register(effects.Spec{
		OracleID:     "a73757e5-3430-42ed-8d1a-922c414c7f21",
		Name:         "Glory of Warfare",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{plus, toughness},
	})
}

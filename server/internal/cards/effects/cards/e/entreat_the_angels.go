package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Entreat the Angels — Sorcery {X}{X}{W}{W}{W} (#1665):
//
//	"Create X 4/4 white Angel creature tokens with flying.
//	 Miracle {X}{W}{W} (You may cast this card for its miracle cost
//	 when you draw it if it's the first card you drew this turn.)"
//
// The miracle cost carries its own X, so CR 107.3b does not lock X at
// zero: a miracle cast announces X exactly as a hard cast does, and
// pays it once rather than twice — five Angels for {5}{W}{W} instead
// of {10}{W}{W}{W}.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b349f018-c20b-48b0-9e65-d5fd56b24b88",
		Name:         "Entreat the Angels",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		// #8015: X 4/4 flying Angels, by either cost's X.
		Purpose:          game.Purpose{TokensCounted: game.TokenCountX, CreatureTokenPower: 4, CreatureTokenToughness: 4, CreatureTokenKeywords: "flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Miracle("{X}{W}{W}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			n := ctx.X()
			if n <= 0 {
				return nil
			}
			return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("4/4 white Angel with flying"), N: n}.Apply(ctx)
		},
	})
}

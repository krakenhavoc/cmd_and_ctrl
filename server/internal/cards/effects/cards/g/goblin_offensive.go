package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Offensive — Sorcery {X}{1}{R}{R} (Urza's Saga, #5624):
//
//	"Create X 1/1 red Goblin creature tokens."
//
// X is read as the spell resolves (CR 107.3); X = 0 creates none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "25cb5c86-83cd-4a06-b0d1-a0f6fc9158a6",
		Name:         "Goblin Offensive",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CreateToken{Controller: ctx.Controller(), Template: effects.TokenCard("1/1 red Goblin"), N: ctx.X()}.Apply(ctx)
		},
	})
}

package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flourishing Forces — Sorcery {G}{W}{W} (Alchemy: Edge of Eternities, S82
// GAP7 f095, #6479):
//
//	"Create a 2/2 colorless Wizard Soldier creature token named Cadet. For
//	 every 3 life you gained this game, create an additional one of those
//	 tokens."
//
// The count is read as the spell resolves from the game-long life-gained
// tally (Player.LifeGainedThisGame, CR 119.3): one Cadet, plus one per full
// three life gained.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5343ee78-44bd-4a0c-a50b-c54e803b280b",
		Name:         "Flourishing Forces",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			n := 1 + ctx.Game.LifeGainedThisGameForEffect(ctx.Controller())/3
			return effects.CreateToken{Template: effects.TokenCard("2/2 colorless Wizard Soldier named Cadet"), N: n}.Apply(ctx)
		},
	})
}

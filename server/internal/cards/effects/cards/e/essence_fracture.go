package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Essence Fracture — Sorcery {3}{U}{U} (Onslaught):
//
//	"Return two target creatures to their owners' hands.
//	 Cycling {2}{U}"
//
// Undo's two-target bounce and the shared cycling ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "31a49fb9-1081-46c3-a352-0444869afdc9",
		Name:         "Essence Fracture",
		Purpose:      game.Purpose{RemovesByBounce: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("two target creatures").WithCount(2, 2),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.BounceEachLegalTarget(ctx.Game, item)
		},
		Activated: []effects.ActivatedAbility{effects.Cycling("{2}{U}")},
	})
}

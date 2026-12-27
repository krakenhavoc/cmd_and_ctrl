package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stir the Grave — Sorcery {X}{B} (Betrayers of Kamigawa, #5602):
//
//	"Return target creature card with mana value X or less from your
//	 graveyard to the battlefield."
//
// The target clause is bound to the announced X (WithManaValueAtMostX,
// Here Comes a New Hero's binding), so a creature card of greater mana
// value is refused at announce and re-checked as the spell resolves (CR
// 608.2b). X = 0 still returns a creature card with mana value 0, and a
// card with {X} in its own cost counts that X as 0 (CR 202.3e).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "296dcc57-5651-4cb1-b89c-fcdd3f5311bd",
		Name:         "Stir the Grave",
		Completeness: effects.CompletenessFull,
		Targets: effects.TargetCardInGraveyard("target creature card with mana value X or less from your graveyard",
			effects.Creature(), effects.YouOwn()).WithManaValueAtMostX(),
		Purpose: effects.ForTargets(effects.Reanimates(0)),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.ReturnFirstLegalGraveyardTargetToBattlefield(ctx.Game, item)
		},
	})
}

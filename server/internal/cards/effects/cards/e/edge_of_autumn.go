package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Edge of Autumn — Sorcery {1}{G} (Future Sight, S82, #5594):
//
//	"If you control four or fewer lands, search your library for a basic land
//	 card, put it onto the battlefield tapped, then shuffle.
//	 Cycling—Sacrifice a land. (Sacrifice a land, Discard this card: Draw a
//	 card.)"
//
// Rampant Growth's search behind an "if" read as the spell resolves
// (CR 608.2c). Cycling is Street Wraith's shape with a sacrifice in place of
// the life: the land is sacrificed as the ability is activated and the card
// is discarded as part of the same cost (CR 702.29a).
//
// No simplification.
func init() {
	cycle := effects.Cycling("{0}")
	cycle.Label = "Cycling—Sacrifice a land. (Sacrifice a land, Discard this card: Draw a card.)"
	cycle.Cost = effects.Plus(effects.SacrificeN(1, "a land", effects.Land()), effects.DiscardThis())
	effects.Register(effects.Spec{
		OracleID:     "42d86827-6459-42fc-86b6-6eb055604c36",
		Name:         "Edge of Autumn",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(effects.MatchingBattlefield(ctx, effects.And(effects.Land(), effects.YouControl()))) > 4 {
				return nil
			}
			return effects.RampantGrowthSearch()(item, ctx)
		},
		Activated: []effects.ActivatedAbility{cycle},
	})
}

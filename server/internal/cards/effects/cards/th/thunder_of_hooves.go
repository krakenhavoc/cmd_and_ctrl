package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thunder of Hooves — Sorcery {3}{R} (Onslaught, #5610):
//
//	"Thunder of Hooves deals X damage to each creature without flying and each
//	 player, where X is the number of Beasts on the battlefield."
//
// Earthquake's body with X counted once as the spell resolves, over every
// player's Beasts. The creatures are snapshotted before the first point
// lands, "without flying" read through the layers, and every seated player
// takes X, the caster included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4b505a4c-ccc3-4461-bbc4-ad5d39f9b879",
		Name:         "Thunder of Hooves",
		Completeness: effects.CompletenessFull,
		// A creature with flying is spared (Partial).
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, AmountIsX: true, Partial: true, SparesKeyword: "flying"}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			x := effects.OldD053CountOnBattlefield(ctx.Game, ctx.Controller(), ctx.TextSubtype("Beast"))
			if x <= 0 {
				return nil
			}
			return effects.DamageEachMatchingAndEachPlayerThen(ctx, effects.And(effects.Creature(), effects.WithoutKeyword("flying")), x, effects.RecipientThen{})
		},
	})
}

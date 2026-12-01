package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hellfire — Sorcery {2}{B}{B}{B} (Legends, S82 OLD batch 876, #5639):
//
//	"Destroy all nonblack creatures. Hellfire deals X plus 3 damage to you, where X is
//	 the number of creatures that died this way."
//
// Bane of Progress's count: the destroy is a sweep whose keyed tail is told how many
// creatures were really destroyed (a regenerated or indestructible one is not counted, and
// does not die), and the damage is dealt by Hellfire to its controller once the sweep is done,
// 3 even when nothing died.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e7b1975d-9574-4333-8530-33167948078a",
		Name:         "Hellfire",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyAllMatching{
				Match:    effects.And(effects.Creature(), effects.Not(effects.OfColor("B"))),
				ThenTail: ctx.ItemTail(oldB876HellfireDamage),
			}.Apply(ctx)
		},
	})
}

// oldB876HellfireDamage is "Hellfire deals X plus 3 damage to you", keyed. An on-disk
// key: never renamed, never reused.
var oldB876HellfireDamage = effects.MassTail("mass/s82-old-b876-hellfire-damage", func(ctx *effects.Context, _ []game.Card, destroyed int) error {
	return effects.DamageController{N: destroyed + 3}.Apply(ctx)
})

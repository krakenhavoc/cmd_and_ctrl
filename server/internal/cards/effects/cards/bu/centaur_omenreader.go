package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Centaur Omenreader — Snow Creature — Centaur Shaman {3}{G}, 3/3 (Future
// Sight, S82, #5594):
//
//	"As long as this creature is tapped, creature spells you cast cost {2}
//	 less to cast."
//
// A cost reduction whose predicate reads the source's live tapped bit
// (Trinisphere's way) and the creature spells its controller casts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "76b65b2a-9905-4857-806a-6dbcf195fc81",
		Name:         "Centaur Omenreader",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(2, "As long as this creature is tapped, creature spells you cast cost {2} less to cast.",
				func(q game.CostQuery) bool {
					return q.Source.Tapped && q.Controller == q.Source.Controller &&
						q.Ability == nil && q.SpecialAction == nil && q.Card.IsCreature()
				}),
		},
	})
}

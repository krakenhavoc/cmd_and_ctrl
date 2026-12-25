package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Silklash Spider — Creature — Spider {3}{G}{G}, 2/7 (Commander 2014, S82 gap
// batch c013, #5553):
//
//	"Reach
//	 {X}{G}{G}: This creature deals X damage to each creature with flying."
//
// Spitting Spider's sweep with X paid in the cost instead of a sacrifice: the
// X is read as the ability resolves and flying is judged then, the Spider
// itself included if it has gained flying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2d0c73da-ed8c-44fc-abd9-7c344b1f890d",
		Name:            "Silklash Spider",
		Completeness:    effects.CompletenessFull,
		XMatters:        true,
		PrintedKeywords: []string{"reach"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}{G}{G}: This creature deals X damage to each creature with flying.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, AmountIsX: true, Partial: true, OnlyKeyword: "flying"}},
			Cost:    effects.ManaCost("{X}{G}{G}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.DamageEachMatching(ctx, effects.And(effects.Creature(), effects.HasKeyword("flying")), ctx.X())
			},
		}},
	})
}

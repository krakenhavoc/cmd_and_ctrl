package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wellwisher — Creature — Elf {1}{G} 1/1 (Secret Lair Drop, S82 older-set gap c005, #5462):
//
//	"{T}: You gain 1 life for each Elf on the battlefield."
//
// The Elves are counted as the ability resolves, every Elf on the battlefield
// whoever controls it, read through the layered view (a changeling counts).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c3b1b7bd-cff8-4275-b6d3-868f4e4b2cc0",
		Name:         "Wellwisher",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: You gain 1 life for each Elf on the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				g.RecomputeLayersIfStaleLocked()
				elf := ctx.TextSubtype("Elf")
				n := 0
				for _, c := range g.BattlefieldCardsForEffect() {
					if !g.SeesForEffect(item.Controller, &c) {
						continue
					}
					if c.HasSubtype(elf) {
						n++
					}
				}
				return effects.GainLife{Amount: n}.Apply(ctx)
			},
		}},
	})
}

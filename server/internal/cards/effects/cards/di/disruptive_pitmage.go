package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Disruptive Pitmage — Creature — Human Wizard {2}{U}, 1/1 (Onslaught):
//
//	"{T}: Counter target spell unless its controller pays {1}.
//	 Morph {U}"
//
// Wizard Replica's counter-unless-paid, with a tap cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "c7a60f81-f7cb-4fd7-b422-963290964069",
		Name:             "Disruptive Pitmage",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{U}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Counter target spell unless its controller pays {1}.",
			Purpose: effects.ForTargets(effects.CountersTarget(0)),
			Cost:    effects.TapCost(),
			Targets: effects.TargetSpell("target spell"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok {
					return nil
				}
				return effects.CounterUnlessPaid{
					StackID:  t.ID,
					Cost:     "{1}",
					Question: "Disruptive Pitmage — pay {1} or your spell is countered",
				}.Apply(ctx)
			},
		}},
	})
}

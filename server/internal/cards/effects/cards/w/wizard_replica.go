package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wizard Replica — Artifact Creature — Wizard {3} 1/3 (Eighth Edition, #5607):
//
//	"Flying
//	 {U}, Sacrifice this creature: Counter target spell unless its controller
//	 pays {2}."
//
// Miscalculation's counter-unless-paid on an activated ability whose cost
// includes the sacrifice, so the Replica is gone before the ability resolves
// and the spell's controller is asked for {2} (CR 118.12).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0ba3b1e0-1790-4247-93ab-72a43e8fb580",
		Name:            "Wizard Replica",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, Sacrifice this creature: Counter target spell unless its controller pays {2}.",
			Purpose: effects.ForTargets(effects.CountersTarget(0)),
			Cost:    effects.Plus(effects.ManaCost("{U}"), effects.SacrificeThis()),
			Targets: effects.TargetSpell("target spell"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok {
					return nil
				}
				return effects.CounterUnlessPaid{
					StackID:  t.ID,
					Cost:     "{2}",
					Question: "Wizard Replica — pay {2} or your spell is countered",
				}.Apply(ctx)
			},
		}},
	})
}

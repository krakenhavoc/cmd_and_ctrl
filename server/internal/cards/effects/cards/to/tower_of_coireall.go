package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tower of Coireall — Artifact {2} (The Dark, S82 OLD b858, #5638):
//
//	"{T}: Target creature can't be blocked by Walls this turn."
//
// Doorman's restriction without the power clause: blockers are read through the layered view, so a
// creature that is a Wall when blockers are declared can't block it. Summoning sickness does not
// apply to an artifact's {T} (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f9afad36-933f-4d18-acb7-32e5cb5c8161",
		Name:         "Tower of Coireall",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target creature can't be blocked by Walls this turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0)),
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.CantBeBlockedThisTurnBySubtypes{Target: id, Subtypes: []string{ctx.TextSubtype("Wall")}, Text: "Walls", Label: "Tower of Coireall — can't be blocked by Walls"}.Apply(ctx)
			},
		}},
	})
}

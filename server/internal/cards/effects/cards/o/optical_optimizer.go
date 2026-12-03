package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const opticalOptimizerDrawGrant = "optical-optimizer/tap-draw"

// Optical Optimizer — Artifact — Contraption (Unstable, S82 GAP7 f148,
// #6479):
//
//	"Whenever you crank this Contraption, until end of turn, target
//	 creature becomes an artifact in addition to its other types and gains
//	 "{T}: Draw a card.""
//
// One effect, one timestamp: the layer 4 type-add and the layer 6 grant of
// an ordinary {T} ability (ADR 0093), until end of turn. The granted
// ability is the creature's own, so summoning sickness applies to it (CR
// 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0679009-36f0-48ba-ae1a-d12091a4c700",
		Name:         "Optical Optimizer",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: opticalOptimizerDrawGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: Draw a card.",
				Cost:    game.AbilityCost{Tap: true},
				Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
				Effect:  effects.Do(effects.DrawCards{N: 1}),
			}},
			Text: "{T}: Draw a card.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Optical Optimizer", opticalOptimizerResolve), effects.TargetCreature("target creature")),
		},
	})
}

func opticalOptimizerResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.GrantAbilitiesFor{
		Target: t.ID,
		Keys:   []string{opticalOptimizerDrawGrant},
		Also:   []game.Mod{game.AddTypesMod("Artifact")},
		Label:  "Optical Optimizer — artifact and {T}: Draw a card",
	}.Apply(ctx)
}

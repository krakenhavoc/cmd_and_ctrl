package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// One-Clown Band — Artifact Creature — Clown Robot Bard {1}{R}, 1/3
// (Unfinity, S82 gap batch f049, #6479):
//
//	"{2}{R}: Target Robot gets +2/+0 until end of turn."
//
// Any Robot on the battlefield, read through the effective subtypes, and the
// band itself is one. Breya's Apprentice's pump on a narrower target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eeaa03c9-533f-4067-a2c8-86f3b9e58583",
		Name:         "One-Clown Band",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{R}: Target Robot gets +2/+0 until end of turn.",
			Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit}),
			Cost:    effects.ManaCost("{2}{R}"),
			Targets: effects.TargetCreature("target Robot", effects.HasSubtype("Robot")),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok || t.Kind != game.TargetCard || !effects.OnBattlefield(g, t.ID) {
					return nil
				}
				return effects.BoostUntilEOT{Target: t.ID, Power: 2, Label: "One-Clown Band — +2/+0"}.Apply(ctx)
			},
		}},
	})
}

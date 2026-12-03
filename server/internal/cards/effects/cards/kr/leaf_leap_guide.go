package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Leaf-Leap Guide — Creature — Frog Scout {G}{U}, 1/1 (Alchemy:
// Bloomburrow, S82 GAP7 f117, #6479):
//
//	"Vigilance
//	 Whenever another creature you control enters, Leaf-Leap Guide and that
//	 creature perpetually get +1/+1.
//	 {1}, {T}: Return another target creature you control to its owner's
//	 hand."
//
// Each other creature entering under your control gives the Guide and that
// creature one perpetual +1/+1 (S7-04); a creature that has already gone
// again by the time the trigger resolves still takes it (it is the same
// card, wherever it is).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "06a2b72c-573c-46db-bc35-2429f696d026",
		Name:            "Leaf-Leap Guide",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.AnotherCreatureEnteredUnderYourControl,
				"Leaf-Leap Guide — it and that creature perpetually get +1/+1", effects.Gap7F117LeafLeapGrow),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, {T}: Return another target creature you control to its owner's hand.",
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost()),
			Targets: effects.Another(effects.TargetCreature("another target creature you control", effects.YouControl())),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
					return nil
				}
				return effects.BounceToHand{Target: t.ID}.Apply(ctx)
			},
		}},
	})
}

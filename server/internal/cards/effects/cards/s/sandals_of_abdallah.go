package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sandals of Abdallah — Artifact {4} (Arabian Nights, S82 OLD batch 893, #5641):
//
//	"{2}, {T}: Target creature gains islandwalk until end of turn. When that creature dies this
//	 turn, destroy this artifact."
//
// The islandwalk is a layer 6 grant that ends at cleanup. The second sentence is a delayed
// triggered ability the resolution creates (CR 603.7a) about that creature as the object it is now
// (CR 400.7), so it fires once if that very object dies this turn. It destroys the Sandals only if
// they are still the permanent that was activated (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ff77074f-48ef-4c01-8ede-4e9be3e483f4",
		Name:         "Sandals of Abdallah",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: Target creature gains islandwalk until end of turn. When that creature dies this turn, destroy this artifact.",
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "islandwalk")),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				target := effects.FirstLegalBattlefieldTarget(ctx)
				if target == uuid.Nil {
					return nil
				}
				if err := (effects.GrantKeywordUntilEOT{
					Target:   target,
					Keywords: []string{"islandwalk"},
					Label:    "Sandals of Abdallah — islandwalk until end of turn",
				}).Apply(ctx); err != nil {
					return err
				}
				creature, ok := effects.BattlefieldCardForEffect(g, target)
				if !ok {
					return nil
				}
				params := game.EffectParams{}
				if sandals, ok := effects.BattlefieldCardForEffect(g, item.SourceCardID); ok {
					params.Object = game.ObjectRef{ID: sandals.InstanceID, Epoch: sandals.ObjectEpoch}
				}
				return effects.DelayedOnEvent{
					Label:      "Sandals of Abdallah — destroy this artifact",
					On:         []game.EventKind{game.EventLTB},
					Condition:  effects.ThatCreatureDiedCondition,
					CondParams: game.EffectParams{Object: game.ObjectRef{ID: target, Epoch: creature.ObjectEpoch}},
					Body:       sandalsOfAbdallahDestroy,
					Params:     params,
				}.Apply(ctx)
			},
		}},
	})
}

// sandalsOfAbdallahDestroy destroys the Sandals if they are still the permanent whose ability was
// activated. An on-disk key: never renamed, never reused.
var sandalsOfAbdallahDestroy = game.DelayedBody("sandals-of-abdallah/destroy-this",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		c, ok := effects.BattlefieldCardForEffect(g, p.Object.ID)
		if !ok || c.ObjectEpoch != p.Object.Epoch {
			return nil
		}
		return effects.DestroyTarget{Target: c.InstanceID}.Apply(effects.NewContext(g, item))
	})

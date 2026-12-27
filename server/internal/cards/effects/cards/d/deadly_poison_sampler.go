package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const deadlyPoisonSamplerGrant = "deadly-poison-sampler/destroy-on-damage"

// Deadly Poison Sampler — Artifact — Contraption (Unstable, S82 GAP7 f145,
// #6479):
//
//	"Whenever you crank this Contraption, until end of turn, target creature
//	 gains "Whenever this creature deals combat damage to a player, destroy
//	 target creature that player controls.""
//
// A layer 6 grant of a triggered ability with its own target, read off the
// event (the player hit), until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fe7aafbf-fd19-44f9-b82f-032ae74e8b6f",
		Name:         "Deadly Poison Sampler",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: deadlyPoisonSamplerGrant,
			Triggered: []game.TriggeredAbility{{
				Watches:     []game.EventKind{game.EventDealDamage},
				DamageWatch: game.DamageWatch{CombatOnly: true},
				AppliesTo:   effects.ThisDealtCombatDamageToAPlayer,
				Key:         "Whenever this creature deals combat damage to a player, destroy target creature that player controls",
				TargetsFrom: effects.TargetCreatureOfThePlayerHit,
				Effect:      effects.DestroyFirstLegalCardTarget,
			}},
			Text: "Whenever this creature deals combat damage to a player, destroy target creature that player controls.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Deadly Poison Sampler", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok {
					return nil
				}
				return effects.GrantAbilitiesFor{Target: t.ID, Keys: []string{deadlyPoisonSamplerGrant}, Label: "Deadly Poison Sampler — destroy on combat damage"}.Apply(ctx)
			}), effects.TargetCreature("target creature")),
		},
	})
}

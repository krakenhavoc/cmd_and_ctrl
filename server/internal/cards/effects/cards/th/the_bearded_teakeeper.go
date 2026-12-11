package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Bearded Teakeeper — {2}{R}{W} Legendary Creature — Human Advisor 4/4
// (Unknown Event, S82 gap7 f072, #6479):
//
//	"Whenever The Bearded Teakeeper enters or attacks, create a Food token.
//	 Foods you control have "Scald — {2}, {T}, Sacrifice this artifact: It deals
//	 2 damage to target opponent.""
//
// Bram, Baguette Brawler's grant over the Foods the Teakeeper's controller
// controls, carrying one activated ability.
//
// No simplification.
func init() {
	const scaldGrant = "the-bearded-teakeeper/scald"
	foods := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && effects.HasSubtype("Food")(g, source.Controller, *target)
	}
	effects.Register(effects.Spec{
		OracleID:     "89dd4e7b-1e70-4f69-bd19-652047b9f0cd",
		Name:         "The Bearded Teakeeper",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("The Bearded Teakeeper — create a Food token", effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
		},
		Grants: []effects.AbilityGrant{{
			Key: scaldGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "Scald — {2}, {T}, Sacrifice this artifact: It deals 2 damage to target opponent.",
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 2)),
				Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
				Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetPlayer {
							return effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: 2}.Apply(ctx)
						}
					}
					return nil
				},
			}},
			Text: "Scald — {2}, {T}, Sacrifice this artifact: It deals 2 damage to target opponent.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilities(foods, scaldGrant),
				`Foods you control have "Scald — {2}, {T}, Sacrifice this artifact: It deals 2 damage to target opponent."`),
		},
	})
}

package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sarkhan, Wanderer to Shiv — Legendary Planeswalker — Sarkhan {3}{R},
// loyalty 4 (Jumpstart: Historic Horizons, S82 GAP8 g006, #6479):
//
//	"+1: Dragon cards in your hand perpetually gain 'This spell costs {1} less
//	 to cast,' and 'You may pay {X} rather than pay this spell's mana cost,
//	 where X is its mana value.'
//	 +1: Conjure a card named Shivan Dragon into your hand.
//	 −2: Sarkhan, Wanderer to Shiv deals 3 damage to target creature."
//
// The cost change is S7-04's perpetual cost kind. The {X} is a bundle this card
// registers (ADR 0093), granted perpetually: the card's own alternative cost
// wherever it is cast from (S8-02), priced at its mana value as it is cast in
// generic mana (game.GrantedAlternativeCost.PricedAtManaValue), so a Dragon
// that gained both costs its mana value less one, all generic.
//
// No simplification.
func init() {
	const key = "sarkhan-wanderer-to-shiv/pay-x"
	effects.Register(effects.Spec{
		OracleID:        "973bd9c2-c2b1-429f-b426-2d722a6a2d63",
		Name:            "Sarkhan, Wanderer to Shiv",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 4,
		Grants: []effects.AbilityGrant{{
			Key: key,
			SelfAlternativeCosts: []game.GrantedAlternativeCost{{
				Offer:             game.AlternativeCost{Key: "perpetual-sarkhan-wanderer-to-shiv-x", Label: "Pay {X}, its mana value"},
				PricedAtManaValue: true,
			}},
			Text: "You may pay {X} rather than pay this spell's mana cost, where X is its mana value.",
		}},
		Activated: []effects.ActivatedAbility{
			{
				Label: "+1: Dragon cards in your hand perpetually gain \"This spell costs {1} less to cast,\" and \"You may pay {X} rather than pay this spell's mana cost, where X is its mana value.\"",
				Cost:  effects.LoyaltyCost(1),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					dragon := ctx.TextSubtype("Dragon")
					return effects.Gap8EachCardInHand(ctx, ctx.Controller(), func(c game.Card) bool { return c.HasSubtype(dragon) },
						game.PerpetualCostLessMod(1), game.GrantAbilitiesMod(key))
				},
			},
			{
				Label:  "+1: Conjure a card named Shivan Dragon into your hand.",
				Cost:   effects.LoyaltyCost(1),
				Effect: effects.Do(effects.CheckConjure("Sarkhan, Wanderer to Shiv", effects.Conjure{Names: []string{"Shivan Dragon"}, Zone: game.ZoneHand})),
			},
			{
				Label:   "−2: Sarkhan, Wanderer to Shiv deals 3 damage to target creature.",
				Cost:    effects.LoyaltyCost(-2),
				Targets: effects.TargetCreature("target creature"),
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 3)),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok {
						return nil
					}
					return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 3}.Apply(ctx)
				},
			},
		},
	})
}

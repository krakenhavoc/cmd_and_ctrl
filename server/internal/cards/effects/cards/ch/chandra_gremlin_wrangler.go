package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chandra, Gremlin Wrangler — Legendary Planeswalker — Chandra {2}{R}{R},
// loyalty 3 (Unknown Event playtest, gap7 f045, #6479):
//
//	"+1: Create a 2/2 red Gremlin creature token.
//	 −2: Chandra, Gremlin Wrangler deals X damage to target creature or
//	     player, where X is the number of Gremlins you control."
//
// "Creature or player" is the printed wording: no planeswalker or battle
// (Firesong and Sunspeaker's target). X is the Gremlins you control as the
// ability resolves, read through the layered view (CR 608.2h), so a token
// made by +1 earlier counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "486757df-23c0-4b53-97c3-c38c4eb32a56",
		Name:            "Chandra, Gremlin Wrangler",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 3,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Create a 2/2 red Gremlin creature token.",
				Cost:    effects.LoyaltyCost(1),
				Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2},
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 red Gremlin"), N: 1}),
			},
			{
				Label: "−2: Chandra, Gremlin Wrangler deals X damage to target creature or player, where X is the number of Gremlins you control.",
				Cost:  effects.LoyaltyCost(-2),
				Targets: func() *game.TargetSpec {
					spec := effects.TargetAny()
					spec.Label = "target creature or player"
					spec.CardOK = func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool { return c.IsCreature() }
					return spec
				}(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if len(item.Targets) == 0 {
						return nil
					}
					x := effects.CountYouControl(ctx, effects.HasSubtype("Gremlin"))
					if x <= 0 {
						return nil
					}
					return effects.DealDamage{Source: ctx.Source(), Target: item.Targets[0].ID, Amount: x}.Apply(ctx)
				},
			},
		},
	})
}

package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Luxior, Ignited — Legendary Artifact Planeswalker — Equipment Luxior {4},
// loyalty 1 (Mystery Booster 2 playtest, #5465):
//
//	"Equipped creature gets +1/+1 for each counter on Luxior, Ignited.
//	 +1: Attach this Equipment to up to one target creature you control.
//	 −2: Equipped creature gets +2/+2 and gains double strike until end of
//	 turn."
//
// A permanent that is both a planeswalker and an Equipment: the type line
// gives it both card types and the Equipment subtype, so it has loyalty and
// loyalty abilities (CR 606) and can be attached to a creature (CR 301.5),
// and nothing in either rule stops the other. It has no equip ability; its
// +1 attaches it (game.AttachSourceForEffect, which refuses a source that
// has left or is a new object, CR 400.7). Damage to it removes loyalty
// counters as for any planeswalker (CR 306.8).
//
// The bonus is a layer-7c static on the equipped creature that counts every
// counter on Luxior (loyalty included), read in the same recompute, so each
// loyalty change moves the size with it. The −2 reads the equipped creature
// as it resolves, or as Luxior last existed if it has left (CR 608.2h).
//
// No simplification.
func init() {
	const name = "Luxior, Ignited"
	effects.Register(effects.Spec{
		OracleID:        "23b10fbe-8de0-4829-ac49-6ff425acca1e",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 1,
		Static: []game.StaticAbility{{
			Label:     "Equipped creature gets +1/+1 for each counter on Luxior, Ignited.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.AttachedToSource,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				if source == nil {
					return
				}
				n := 0
				for _, v := range source.Counters {
					n += v
				}
				c.Power += n
				c.Toughness += n
			},
		}},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Attach this Equipment to up to one target creature you control.",
				Cost:    effects.LoyaltyCost(1),
				Targets: effects.TargetCreature("up to one target creature you control", effects.YouControl()).WithCount(0, 1),
				Effect:  effects.AttachSourceToTarget,
			},
			{
				Label: "−2: Equipped creature gets +2/+2 and gains double strike until end of turn.",
				Cost:  effects.LoyaltyCost(-2),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					info, ok := ctx.SourcePermanent()
					if !ok || info.AttachedTo.Kind != game.TargetCard || !effects.OnBattlefield(g, info.AttachedTo.ID) {
						return nil
					}
					host := info.AttachedTo.ID
					if err := (effects.BoostUntilEOT{Target: host, Power: 2, Toughness: 2, Label: name + " — +2/+2 until end of turn"}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{Target: host, Keywords: []string{"double strike"}, Label: name + " — double strike until end of turn"}.Apply(ctx)
				},
			},
		},
	})
}

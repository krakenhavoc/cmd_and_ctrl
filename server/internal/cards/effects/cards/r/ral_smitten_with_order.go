package cardsr

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ral, Smitten with Order — Legendary Planeswalker — Ral {2}{U}{R},
// loyalty 4 (punk):
//
//	"Law and Ardor — Ral, Smitten with Order can be your commander. If he
//	 is, a Tomik card can also be your commander.
//	 +1: Target creature you control gets +1/+1 until end of turn. If that
//	 creature is Tomik, he gains double strike until end of turn.
//	 −1: Ral deals 2 damage to any target
//	 −8: Until end of turn, instant and sorcery cards in your graveyard
//	 gain flashback 1 and storm."
//
// Law and Ardor is a deck-construction rule read off the oracle text by the
// deck checker (deck/commander_variants.go, S7-22): nothing in the game.
// "Is Tomik" is a Tomik card as that rule reads one: its name's first word
// is Tomik, or it has the subtype.
//
// Built under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): the −8's flashback and storm stay with each card as it is cast
// from the graveyard; the granted storm works on the stack, the way a
// granted flashback does. The flashback is Past in Flames' grant at {1};
// storm is GrantStormToGraveyardCasts over the same cards, both locked as
// the ability resolves (CR 611.2c).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8f8aefe6-3364-49c8-b559-1853c778a403",
		Name:            "Ral, Smitten with Order",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"The −8's storm stays with each card you cast from your graveyard that turn, so it copies the spell as it is cast."},
		StartingLoyalty: 4,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Target creature you control gets +1/+1 until end of turn. If that creature is Tomik, he gains double strike until end of turn.",
				Cost:    effects.LoyaltyCost(1),
				Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
				Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit, Pump: &game.Pump{Power: 1, Toughness: 1}}),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					if err := (effects.BoostUntilEOT{Target: id, Power: 1, Toughness: 1, Label: "Ral, Smitten with Order — +1/+1"}).Apply(ctx); err != nil {
						return err
					}
					if c, ok := g.LookupCardForEffect(id); ok && isTomik(c) {
						return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"double strike"}, Label: "Ral, Smitten with Order — double strike"}.Apply(ctx)
					}
					return nil
				},
			},
			{
				Label:   "−1: Ral deals 2 damage to any target",
				Cost:    effects.LoyaltyCost(-1),
				Targets: effects.TargetAny(),
				Purpose: game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 2))},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.ResolveSteps(effects.DamageTheClauseTarget(0, 2))(item, effects.NewContext(g, item))
				},
			},
			{
				Label: "−8: Until end of turn, instant and sorcery cards in your graveyard gain flashback 1 and storm.",
				Cost:  effects.LoyaltyCost(-8),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					cards := effects.InstantAndSorceryCardIDsInGraveyard(g, item.Controller)
					if err := (effects.GrantCastFromYourGraveyard{
						Filter:            game.PermissionFilter{InstantOrSorceryOnly: true},
						AltCostKey:        "flashback",
						Cost:              "{1}",
						ExileOnResolution: true,
						Label:             "Flashback {1} (Ral, Smitten with Order)",
					}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantStormToGraveyardCasts(ctx, cards, "Ral, Smitten with Order — storm")
				},
			},
		},
	})
}

// isTomik is "that creature is Tomik": a Tomik card, its name's first word
// (before a comma or a space) Tomik, or the subtype Tomik.
func isTomik(c game.Card) bool {
	name := c.Name
	if i := strings.IndexAny(name, ", "); i >= 0 {
		name = name[:i]
	}
	return name == "Tomik" || c.HasSubtype("Tomik")
}

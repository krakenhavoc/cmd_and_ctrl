package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oko, Lord of the Fae — {1}{W}{W} Legendary Planeswalker — Oko, loyalty 3
// (Alchemy: Foundations, GAP8 batch g012, #6479):
//
//	"Creatures can't attack planeswalkers you control unless their
//	 controller pays {1} for each of those creatures.
//	 +1: Up to one target artifact or creature loses all abilities until
//	 your next turn.
//	 −1: Create a 2/2 white Ox creature token.
//	 −7: You get an emblem with "At the beginning of your upkeep, conjure a
//	 random planeswalker card into exile. You may cast that card this turn
//	 without paying its mana cost.""
//
// The static is Onakke Oathkeeper's planeswalker-only attack tax (CR 508.1h).
// The +1 is a layer-6 "loses all abilities" scoped effect lasting until its
// controller's next turn (CR 611.2a, 613.1f). The −1 makes the printed Ox.
// The emblem's upkeep trigger conjures one catalog planeswalker card, drawn
// on the keyed pick stream (the owner's Q2 a makes the C2 catalog the pool),
// face up into exile, and offers its cast without paying its mana cost until
// end of turn at its normal timing. No simplification.
func init() {
	const emblemText = "At the beginning of your upkeep, conjure a random planeswalker card into exile. You may cast that card this turn without paying its mana cost."
	effects.Register(effects.Spec{
		OracleID:        "f34f2d6f-2843-4f13-9e7b-63a934a5e66e",
		Name:            "Oko, Lord of the Fae",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 3,
		AttackTaxes: []game.AttackTax{effects.PlaneswalkersOnlyAttackTax("{1}",
			"Creatures can't attack planeswalkers you control unless their controller pays {1} for each of those creatures.")},
		Emblem: &effects.EmblemSpec{
			Label: "Oko, Lord of the Fae emblem",
			Text:  emblemText,
			Triggered: []game.TriggeredAbility{
				effects.AtYourUpkeep("Oko, Lord of the Fae emblem — conjure a random planeswalker card into exile; you may cast it this turn without paying its mana cost",
					func(g *game.Game, item *game.StackItem) error {
						return effects.ConjureRandomCatalogCardIntoExileCastFree(effects.NewContext(g, item),
							game.CatalogCardFilter{CardType: "planeswalker"},
							"Oko, Lord of the Fae", "Oko, Lord of the Fae emblem — you may cast that card this turn without paying its mana cost")
					}),
			},
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Up to one target artifact or creature loses all abilities until your next turn.",
				Cost:    effects.LoyaltyCost(1),
				Targets: effects.TargetPermanent("up to one target artifact or creature", effects.Or(effects.Artifact(), effects.Creature())).WithCount(0, 1),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.ScopedEffectFor{
						Target:   id,
						Mods:     []game.Mod{game.LoseAllAbilitiesMod()},
						Duration: effects.DurationUntilYourNextTurn(ctx, ctx.Controller()),
						Label:    "Oko, Lord of the Fae — loses all abilities until your next turn",
					}.Apply(ctx)
				},
			},
			{
				Label:   "−1: Create a 2/2 white Ox creature token.",
				Cost:    effects.LoyaltyCost(-1),
				Purpose: game.Purpose{Tokens: 1},
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 white Ox"), N: 1}),
			},
			{
				Label:  "−7: You get an emblem with \"" + emblemText + "\"",
				Cost:   effects.LoyaltyCost(-7),
				Effect: effects.Do(effects.CreateEmblem{}),
			},
		},
	})
}

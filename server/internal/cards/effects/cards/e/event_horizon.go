package cardse

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Event Horizon — Plane — Blind Eternities (Unknown Event playtest, GAP10
// seam S10-06, owner answer Q27; S82 #6479):
//
//	"Nonbasic lands are Wastes.
//	 Whenever you tap a permanent for {C}, add an additional {C}.
//	 Whenever chaos ensues, choose one —
//	 • Draw four cards.
//	 • Destroy target permanent.
//	 • You may return target creature card from your graveyard to the
//	   battlefield."
//
// A plane (ADR 0216): its statics reach every player's permanents while it
// is face up, and "you" is the planar controller. "Nonbasic lands are
// Wastes" is built on the owner's Q27 reading (docs/rulings/un-readings.md):
// each nonbasic land loses its land types and the abilities its text gives
// it (layer 4, Blood Moon's static with no land type to set, CR 305.7), is
// named Wastes (layer 3, CR 612.8) and has "{T}: Add {C}." (layer 6, so it
// survives the layer-4 loss). It does not become basic: the test is the
// supertype (CR 205.4c), so basic lands, Wastes included, are untouched.
// The mana trigger is Forsaken Monument's (CR 605.1b): a mana ability with
// {T} in its cost that made {C}, one more {C}. The chaos ability is modal
// (CR 700.2); its third mode asks "you may" as it resolves.
const eventHorizonWastesGrant = "event-horizon/wastes-colorless"

var eventHorizonReturn = effects.MayReturnCarriedCardToTheBattlefield("confirm/event-horizon-return-creature")

func init() {
	chaos := effects.WheneverChaosEnsues("Event Horizon — choose one",
		func(*game.Game, *game.StackItem) error { return nil })
	chaos.Modes = effects.ChooseOne(
		effects.ModeDoing("Draw four cards.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.DrawCards{N: 4}.Apply(ctx)
			}),
		effects.ModeDoing("Destroy target permanent.",
			effects.TargetPermanent("target permanent", effects.Permanent()),
			effects.DestroyTheModesTarget),
		effects.ModeDoing("You may return target creature card from your graveyard to the battlefield.",
			effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn()),
			effects.MayReturnTheModesTargetToTheBattlefield("Event Horizon — return the creature card to the battlefield?", eventHorizonReturn)),
	)
	effects.Register(effects.Spec{
		OracleID:        "41babf95-a5f8-42a8-92f5-df2032b1ba2a",
		Name:            "Event Horizon",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats: []string{
			"Nonbasic lands lose their land types and abilities, are named Wastes and have \"{T}: Add {C}\", but do not become basic.",
		},
		Static: []game.StaticAbility{
			effects.Labelled(effects.SetsBasicLandType(effects.IsNonbasicLand, nil, nil), "Nonbasic lands lose their land types and other abilities."),
			{
				Label:     "Nonbasic lands are named Wastes.",
				Layer:     game.Layer3Text,
				AppliesTo: effects.IsNonbasicLand,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Name = "Wastes"
					c.AllNonlegendaryCreatureNames = false
					c.AllCardNames = false
				},
			},
			effects.Labelled(effects.GrantAbilities(effects.IsNonbasicLand, eventHorizonWastesGrant), "Nonbasic lands have \"{T}: Add {C}.\""),
		},
		Grants: []effects.AbilityGrant{effects.TapForManaGrant(eventHorizonWastesGrant, "{C}", "Add {C}", "{T}: Add {C}.")},
		ManaTriggers: []game.ManaTrigger{{
			Label: "Event Horizon — add an additional {C}",
			AppliesTo: func(prod game.ManaProduced, source *game.Card, _ *game.Game) bool {
				return prod.Controller == source.Controller && slices.Contains(prod.Colors, "C")
			},
			Produced: effects.AddsFixedMana("{C}"),
		}},
		Triggered: []game.TriggeredAbility{chaos},
	})
}

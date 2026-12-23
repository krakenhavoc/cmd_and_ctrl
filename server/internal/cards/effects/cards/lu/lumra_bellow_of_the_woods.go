package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lumra, Bellow of the Woods — Legendary Creature — Elemental Bear
// {4}{G}{G}, */* (EDHREC rank 1129):
//
//	"Reach, vigilance
//	 Lumra's power and toughness are each equal to the number of lands
//	 you control.
//	 When Lumra enters, mill four cards. Then return all land cards
//	 from your graveyard to the battlefield tapped."
//
// The lands deck's six-drop. Reach and vigilance ride PrintedKeywords;
// the P/T is a Layer 7a characteristic-defining ability (Adeline's
// shape) that SETS both values to the land count on every recompute,
// so the lands the ETB returns are counted the moment they land. The
// ETB is the mill then Splendid Reclamation's body — every land card
// in the graveyard, the four just milled included, back at once: one
// entry, tapped as they enter (#1867).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "97a84e9d-bfc4-4ca2-b1e8-908dba56ccdb",
		Name:            "Lumra, Bellow of the Woods",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{SizeCounts: game.SizeCountsLands}, // #6699
		PrintedKeywords: []string{"reach", "vigilance"},
		Static: []game.StaticAbility{{
			Label:    "Power and toughness are each equal to the number of lands you control.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7A_CDA,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.B10LandsControlled(g, source.Controller)
				c.Power = n
				c.Toughness = n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Lumra — mill four, then return all land cards from your graveyard tapped", effects.Do(
				// The lands return after the mill, and wait for a prompt it asks (CR 608.2c, #4155).
				effects.MillCards{N: 4},
				effects.Instruction(func(ctx *effects.Context) error {
					return effects.B10ReturnAllLandCardsFromGraveyardTapped(ctx, ctx.Controller())
				}),
			)),
		},
	})
}

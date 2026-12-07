package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hydroponics Architect — Creature — Insect {U}, 1/2 (Alchemy: Edge of
// Eternities, S82 GAP8 g005, #6479):
//
//	"Flying
//	 Whenever this creature attacks, a random land card in your library
//	 perpetually becomes a basic Island in addition to its other types and
//	 gains "When this land enters, draw a card.""
//
// The land is picked by the keyed pick stream. "A basic Island in addition
// to its other types" is the Basic supertype and the Island subtype added in
// layer 4 (S7-04's AddSupertypes and AddSubtypes), so on the battlefield it
// taps for {U} (CR 305.6) and it is a basic land card for every rule that
// asks. The gained ability is a bundle this card registers (ADR 0093). All
// three share one timestamp.
//
// No simplification.
func init() {
	const key = "hydroponics-architect/enters-draw"
	effects.Register(effects.Spec{
		OracleID:        "46827b9f-611a-4fb5-a892-687e7e2c5f58",
		Name:            "Hydroponics Architect",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisEnters("This land — draw a card", effects.Do(effects.DrawCards{N: 1})),
			},
			Text: "When this land enters, draw a card.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Hydroponics Architect — a random land card in your library perpetually becomes a basic Island and gains \"When this land enters, draw a card.\"",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					ids := effects.RandomLibraryCards(ctx, ctx.Controller(), func(c game.Card) bool { return c.IsLand() }, 1)
					if len(ids) == 0 {
						return nil
					}
					return effects.PerpetuallyModifyCard(ctx, ids[0],
						game.AddSupertypesMod("Basic"), game.AddSubtypesMod(ctx.TextSubtype("Island")), game.GrantAbilitiesMod(key))
				}))),
		},
	})
}

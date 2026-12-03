package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Topsoil Turner — Creature — Treefolk Druid {2}{G}, 2/4 (Alchemy: Lorwyn
// Eclipsed, S82 GAP7 f122, #6479):
//
//	"Reach
//	 When this creature enters, each Forest and Treefolk card in your hand
//	 perpetually gains "{T}: Add {G}{G}.""
//
// The quoted mana ability is a bundle this card registers (ADR 0093, S7-04),
// given to each Forest card and each Treefolk card in the hand as the trigger
// resolves; it stays with the card in every zone. A Forest that is also a
// Treefolk gains it once.
//
// No simplification.
const topsoilTurnerGrant = "topsoil-turner/tap-add-gg"

func init() {
	effects.Register(effects.Spec{
		OracleID:        "b59d08c3-5606-4b43-ab26-e631ebf54af4",
		Name:            "Topsoil Turner",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Grants: []effects.AbilityGrant{{
			Key: topsoilTurnerGrant,
			Mana: []effects.ManaAbility{{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{G}{G}",
				Label:    "{T}: Add {G}{G}",
			}},
			Text: "{T}: Add {G}{G}.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Topsoil Turner — each Forest and Treefolk card in your hand perpetually gains \"{T}: Add {G}{G}.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					forest, treefolk := ctx.TextSubtype("Forest"), ctx.TextSubtype("Treefolk")
					cards := effects.Gap7F122HandCards(g, ctx.Controller(), func(c game.Card) bool {
						return c.HasSubtype(forest) || c.HasSubtype(treefolk)
					})
					return effects.Gap7F122PerpetuallyEach(ctx, cards, game.GrantAbilitiesMod(topsoilTurnerGrant))
				}),
		},
	})
}

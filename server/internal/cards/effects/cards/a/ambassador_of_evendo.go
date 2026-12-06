package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ambassador of Evendo — Creature — Insect Advisor {G}{U}, 1/3 (Alchemy:
// Edge of Eternities remix, S82 GAP7 f204, #6479):
//
//	"Landfall — Whenever a land you control enters, a random land card in your
//	 library perpetually gains "Whenever this land becomes tapped, draw a
//	 card.""
//
// The land is chosen by the keyed pick stream among the land cards of your
// library. The gained ability is a bundle this card registers (ADR 0093, S7-04):
// a trigger on the land's own tap, from any source (a mana ability's tap
// included), so it follows the card out of the library and onto the battlefield.
//
// No simplification.
const ambassadorTapDraw = "ambassador-of-evendo/tap-draw"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "061e7077-115b-4a37-b574-8fd4757d4bce",
		Name:         "Ambassador of Evendo",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: ambassadorTapDraw,
			Triggered: []game.TriggeredAbility{
				effects.OnAny([]game.EventKind{game.EventTapCard, game.EventAttack}, effects.ThisBecameTapped,
					"Whenever this land becomes tapped, draw a card",
					effects.Do(effects.Instruction(func(ctx *effects.Context) error {
						return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
					}))),
			},
			Text: "Whenever this land becomes tapped, draw a card.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Landfall("Ambassador of Evendo — a random land card in your library perpetually gains \"Whenever this land becomes tapped, draw a card.\"",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					ids := effects.RandomLibraryCards(ctx, ctx.Controller(), func(c game.Card) bool { return c.IsLand() }, 1)
					if len(ids) == 0 {
						return nil
					}
					return effects.PerpetuallyModifyCard(ctx, ids[0], game.GrantAbilitiesMod(ambassadorTapDraw))
				}))),
		},
	})
}

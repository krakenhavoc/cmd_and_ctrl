package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Valiant Batrider — Creature — Human Knight {2}{W}, 3/3 (Alchemy: Lost
// Caverns of Ixalan, S82 GAP7 f096, #6479):
//
//	"Flying
//	 Whenever Valiant Batrider deals combat damage to a player, that player
//	 gets a one-time boon with "When you cast a noncreature spell, you may pay
//	 {1}. If you don't, each opponent draws a card.""
//
// The boon goes to the damaged player (the trigger's event names them), not
// to the Batrider's controller; "you" and "each opponent" in the boon are its
// owner and that player's opponents. The cast trigger offers the {1}
// (PayUnless: paying, or being unable to, are the two branches) and each
// opponent of the owner draws if they don't pay. The boon is gone once it has
// triggered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "22d7431e-0ae1-47e7-916e-f656880aec9c",
		Name:            "Valiant Batrider",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Valiant Batrider — that player gets a one-time boon",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.CreateEmblem{Player: ctx.Trigger().Event.Target}.Apply(ctx)
				}),
		},
		Emblem: &effects.EmblemSpec{
			Label: "Valiant Batrider boon",
			Text:  "When you cast a noncreature spell, you may pay {1}. If you don't, each opponent draws a card.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.On(game.EventCast, effects.YouCast(effects.Noncreature()),
					"Valiant Batrider boon — you may pay {1}; if you don't, each opponent draws a card",
					func(g *game.Game, item *game.StackItem) error {
						return effects.PayUnless{
							Chooser:  item.Controller,
							Cost:     "{1}",
							Question: "Valiant Batrider boon — pay {1}? If you don't, each opponent draws a card.",
							Else:     valiantBatriderOpponentsDraw,
						}.Apply(effects.NewContext(g, item))
					}),
			},
		},
	})
}

// valiantBatriderOpponentsDraw is "If you don't, each opponent draws a card":
// the boon owner's opponents, in turn order from the active player.
var valiantBatriderOpponentsDraw = effects.PayUnlessElse("pay-unless/valiant-batrider-opponents-draw",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		for _, opp := range ctx.Opponents() {
			if err := (effects.DrawCards{Player: opp, N: 1}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})

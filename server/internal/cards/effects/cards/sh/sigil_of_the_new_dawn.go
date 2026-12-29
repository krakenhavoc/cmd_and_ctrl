package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sigil of the New Dawn — Enchantment {3}{W} (Onslaught, S82, #5610):
//
//	"Whenever a creature is put into your graveyard from the battlefield,
//	 you may pay {1}{W}. If you do, return that card to your hand."
//
// Nim Deathmantle's pay-on-resolution trigger over the controller's own
// graveyard: the creature died as a creature (CR 603.10a) and its owner is
// the Sigil's controller. The {1}{W} is paid as the trigger resolves, and the
// card must still be that object in the graveyard to be returned (a token
// never is, CR 111.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cb029c0f-b08a-4952-b236-8166b9f17119",
		Name:         "Sigil of the New Dawn",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.DiedCreature(ev, g)
				return ok && c.Owner == source.Controller
			}, "Sigil of the New Dawn — you may pay {1}{W} to return that card to your hand",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{1}{W}",
						Question: "Sigil of the New Dawn — pay {1}{W} to return that card to your hand?",
						Then:     sigilOfTheNewDawnPaid,
					}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

// sigilOfTheNewDawnPaid is the paid half, keyed: the card the trigger's event
// names returns from the graveyard it is still in. An on-disk key: never
// renamed, never reused.
var sigilOfTheNewDawnPaid = effects.PayUnlessBranches("pay-unless/s82-old-d050-sigil-of-the-new-dawn-return",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		item := ctx.Item
		if item == nil || item.Trigger == nil {
			return nil
		}
		id := item.Trigger.Event.CardID
		z := ctx.Game.FindCardZoneForEffect(id)
		if z == nil || z.Kind != game.ZoneGraveyard {
			return nil
		}
		return effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneHand}.Apply(ctx)
	}, nil)

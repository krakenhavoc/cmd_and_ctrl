package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reborn Hero — Creature — Human Soldier {2}{W}, 2/2 (Torment, #5612):
//
//	"Vigilance
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature has "When this creature dies, you may pay {W}{W}. If you
//	 do, return this card to the battlefield under your control.""
//
// A leaves-the-battlefield ability looks back to the moment before the
// creature died (CR 603.10a), so threshold counts the OTHER cards in the
// graveyard (OldD006ThresholdBeforeLeaving). The payment is optional and made
// as the trigger resolves (MayPay); the card returns as a new object (CR
// 400.7) only if it is still in the graveyard.
//
// No simplification.
func init() {
	const label = "Reborn Hero — you may pay {W}{W}; if you do, return it to the battlefield"
	dies := effects.On(game.EventLTB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return effects.CardDied(ev, source) && effects.KeywordSliceContains(lki.Types, "Creature") && effects.OldD006ThresholdBeforeLeaving(g, ev, source)
	}, label, func(g *game.Game, item *game.StackItem) error {
		return effects.MayPay{
			Chooser:  item.Controller,
			Cost:     "{W}{W}",
			Question: "Reborn Hero — pay {W}{W} to return it to the battlefield under your control?",
			Then:     rebornHeroPaid,
		}.Apply(effects.NewContext(g, item))
	})
	effects.Register(effects.Spec{
		OracleID:        "5562b4bd-1485-47d4-a087-d93dafc37272",
		Name:            "Reborn Hero",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered:       []game.TriggeredAbility{dies},
	})
}

var rebornHeroPaid = effects.PayUnlessBranches("pay-unless/old-d006-reborn-hero-return",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		id := ctx.Item.SourceCardID
		if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
			return nil
		}
		_, err := ctx.Game.ReturnToBattlefieldForEffect(id, ctx.Controller(), false)
		return err
	}, nil)

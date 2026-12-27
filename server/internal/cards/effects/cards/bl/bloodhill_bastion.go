package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bloodhill Bastion — Plane — Equilor (March of the Machine Commander, S82
// gap7 f001, #6479):
//
//	"Whenever a creature enters, it gains double strike and haste until end
//	 of turn.
//	 Whenever chaos ensues, exile target nontoken creature you control, then
//	 return it to the battlefield under your control."
//
// A plane (ADR 0216 §6): its abilities function only while it is face up in
// the command zone (CR 901.7), controlled by the planar controller (CR
// 901.6). The first watches every creature that enters, any player's, token
// or card, and grants the keywords to that object; one that has left the
// battlefield before the trigger resolves is a new object (CR 400.7) and
// gains nothing. The chaos ability (CR 311.7) is a flicker: the card returns
// as a new object under the planar controller's control.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ce8139b9-31f3-464d-86ea-7efbdbfce478",
		Name:         "Bloodhill Bastion",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B33AnyCreatureEntered(ev, g)
			}, "Bloodhill Bastion — it gains double strike and haste until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					info, ok := ctx.TriggeringPermanent()
					if !ok || info.Left {
						return nil
					}
					return effects.GrantKeywordUntilEOT{
						Target:   item.Trigger.Event.CardID,
						Keywords: []string{"double strike", "haste"},
						Label:    "Bloodhill Bastion — double strike and haste until end of turn",
					}.Apply(ctx)
				}),
			effects.Targeting(effects.FlickersItsTarget(effects.WheneverChaosEnsues("Bloodhill Bastion — exile target nontoken creature you control, then return it to the battlefield under your control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.Flicker{Target: t, Controller: ctx.Controller()}.Apply(ctx)
				})),
				effects.TargetCreature("target nontoken creature you control", effects.YouControl(), effects.Not(effects.IsTokenPredicate()))),
		},
	})
}

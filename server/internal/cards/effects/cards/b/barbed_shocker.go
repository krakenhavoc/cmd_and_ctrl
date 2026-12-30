package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Barbed Shocker — Creature — Insect {3}{R}, 2/2 (Conspiracy, S82 gap batch
// c015, #5557):
//
//	"Trample, haste
//	 Whenever this creature deals damage to a player, that player discards all
//	 the cards in their hand, then draws that many cards."
//
// Trample and haste ride PrintedKeywords. The trigger is Robber Fly's wheel on
// the player the Shocker damaged, combat or not, once per damage event: the
// whole hand is discarded first and the same number drawn after, so a player
// with an empty hand draws nothing. The victim is read off the damage event.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ae5cf0da-bea8-4ba7-9fb3-0fcb076257ae",
		Name:            "Barbed Shocker",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.WithDamageBySelf(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Kind == game.EventDealDamage && ev.Source == source.InstanceID && ev.Amount > 0 && g.PlayerByIDForEffect(ev.Target) != nil
			}, "Barbed Shocker — that player discards all the cards in their hand, then draws that many cards",
				func(g *game.Game, item *game.StackItem) error {
					victim := item.Trigger.Event.Target
					n, err := effects.DiscardWholeHand(g, victim)
					if err != nil || n == 0 {
						return err
					}
					return effects.DrawCards{Player: victim, N: n}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

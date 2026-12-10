package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crovax — Vanguard (Vanguard series, hand +2, life +0):
//
//	"Whenever a creature you control deals damage to a creature or player, you
//	 gain 1 life."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232), once for each creature its owner controls that deals damage,
// combat or not, to a creature or a player (not to a planeswalker or a
// battle). The life is gained as the trigger resolves, whether or not the
// creature is still there (CR 603.10a). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f9831319-0f61-4b10-b5fb-163e6d5b54c6",
		Name:         "Crovax",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || ev.Amount <= 0 {
					return false
				}
				dealer, ok := g.LookupCardForEffect(ev.Source)
				if !ok || !dealer.IsCreature() || dealer.Controller != source.Controller {
					return false
				}
				if g.PlayerByIDForEffect(ev.Target) != nil {
					return true
				}
				victim, ok := g.LookupCardForEffect(ev.Target)
				return ok && victim.IsCreature()
			}, "Crovax — you gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
		},
	})
}

package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ichneumon Druid — Creature — Human Druid {1}{G}{G}, 1/1 (Legends, S82 OLD
// batch 868, #5639):
//
//	"Whenever an opponent casts an instant spell other than the first instant
//	 spell that player casts each turn, this creature deals 4 damage to that
//	 player."
//
// The cast path bumps the caster's per-turn Instants tally before it emits
// EventCast (as Curse of Shaken Faith's spell count), so a tally of two or more
// on an instant spell means it is not that player's first instant. The Druid
// deals the damage, as it last existed if it has left (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6aba2a04-0117-429e-a5df-6ba4645129d8",
		Name:         "Ichneumon Druid",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !g.IsOpponent(source.Controller, ev.Actor) {
					return false
				}
				spell, ok := g.LookupCardForEffect(ev.CardID)
				return ok && spell.IsInstant() && g.CastTallyFor(ev.Actor).Instants >= 2
			}, "Ichneumon Druid — it deals 4 damage to that player",
				func(g *game.Game, item *game.StackItem) error {
					victim := item.Trigger.Event.Actor
					if g.PlayerByIDForEffect(victim) == nil {
						return nil
					}
					return g.DealDamageToPlayerForEffect(item.SourceCardID, victim, 4)
				}),
		},
	})
}

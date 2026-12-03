package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Quicksilver Servitor — Creature — Phyrexian Cleric {2}{U}, 3/3 (Alchemy:
// Phyrexia, S82 GAP7 f099, #6479):
//
//	"Ward {2}
//	 Whenever you cast a spell from among cards put into your hand this turn,
//	 proliferate."
//
// "Put into your hand this turn" is read off the turn's event log: the card
// the spell was cast from was drawn (EventDrawCard) or moved into a hand
// (EventZoneMove to the hand) at some point this turn, before the cast. The
// cast may be from the hand or, for a card that kept its history, anywhere the
// player may cast it from; proliferate is the shared keyword action (the
// controller chooses the permanents and players).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "db12788a-3bfa-402a-8e53-4c32578547bf",
		Name:         "Quicksilver Servitor",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Quicksilver Servitor — ward {2}"),
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventCast || ev.Actor != source.Controller {
					return false
				}
				for _, e := range g.EventsThisTurn() {
					if e.CardID != ev.CardID {
						continue
					}
					if e.Kind == game.EventDrawCard || (e.Kind == game.EventZoneMove && e.NewZone == game.ZoneHand) {
						return true
					}
				}
				return false
			}, "Quicksilver Servitor — proliferate", effects.Do(effects.Proliferate{})),
		},
	})
}

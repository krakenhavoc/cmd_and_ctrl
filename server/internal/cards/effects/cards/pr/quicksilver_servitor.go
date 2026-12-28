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
// "Put into your hand this turn" is read off the turn's event log: the spell
// was cast from your hand, and its card's latest move before the cast is one
// into that hand this turn, a draw or any other. A card that left the hand
// again and was cast from somewhere else is a new object (CR 400.7).
// Proliferate is the shared keyword action (the controller chooses the
// permanents and players).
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
				return ev.Kind == game.EventCast && ev.Actor == source.Controller &&
					g.PlayedFromOwnHandForEffect(ev) && effects.PutThereThisTurnBefore(g, ev)
			}, "Quicksilver Servitor — proliferate", effects.Do(effects.Proliferate{})),
		},
	})
}

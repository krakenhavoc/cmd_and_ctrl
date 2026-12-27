package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kavu Predator — Creature — Kavu {1}{G}, 2/2 (Duel Decks: Divine vs.
// Demonic, S82 OLD gap batch c017, #5562):
//
//	"Trample
//	 Whenever an opponent gains life, put that many +1/+1 counters on this
//	 creature."
//
// One trigger per life-gain event of an opponent of the Predator's controller
// (Punishing Fire's reading), putting counters equal to that event's amount
// (War Elemental's). Life the controller gains does nothing.
//
// No simplification.
func init() {
	const name = "Kavu Predator"
	effects.Register(effects.Spec{
		OracleID:        "728464a2-9cb6-409a-a6c4-94e796a27995",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventChangeLife, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Kind == game.EventChangeLife && ev.Amount > 0 && g.IsOpponent(source.Controller, ev.Target)
			}, name+" — put that many +1/+1 counters on it", effects.PutThatManyCountersOnThisFromTheEvent),
		},
	})
}

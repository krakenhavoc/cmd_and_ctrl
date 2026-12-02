package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Resolute Veggiesaur — Creature — Dinosaur Employee {2}{G}, 3/3 (Unfinity,
// S82 gap7 batch f024):
//
//	"Trample
//	 Whenever you roll your third die each turn, put a +1/+1 counter on this
//	 creature."
//
// The dice you rolled this turn are counted off the turn's roll events, one
// per kept die (an ignored roll never happened, CR 706.6); only the die that
// is the third triggers it, so a fourth and fifth do nothing. A planar die
// is a roll but not a die with a number: it counts as a die rolled (CR 901.9)
// and so can be the third.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9b0607d6-1f24-441f-b310-aa2c148726a7",
		Name:            "Resolute Veggiesaur",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventRollDie, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventRollDie || ev.Actor == uuid.Nil || ev.Actor != source.Controller {
					return false
				}
				before := 0
				for _, e := range g.EventsThisTurn() {
					if e.Kind == game.EventRollDie && e.Actor == ev.Actor && e.Seq < ev.Seq {
						before++
					}
				}
				return before == 2
			}, "Resolute Veggiesaur — a +1/+1 counter on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}

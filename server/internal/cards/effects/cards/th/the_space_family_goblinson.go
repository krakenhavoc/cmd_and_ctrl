package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Space Family Goblinson — Legendary Creature — Goblin Guest {2}{R}{G},
// 1/1 (Unfinity, S82 gap7 f025):
//
//	"The Space Family Goblinson has trample as long as you've rolled three or
//	 more dice this turn.
//	 Whenever you roll a die, put a +1/+1 counter on The Space Family
//	 Goblinson."
//
// "Whenever you roll a die" is one trigger per die, not per instruction
// (contrast "one or more dice"): two dice rolled together put two counters
// on it. The trample reads the turn's roll events through the layered view.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "63132b61-a684-4900-baf2-818904805208",
		Name:         "The Space Family Goblinson",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.KeywordGrant(func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.SelfOnly(target, g, source) && effects.DiceRolledThisTurnAtLeast(g, source.Controller, 3)
			}, "trample"),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventRollDie,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Kind == game.EventRollDie && ev.Actor == source.Controller
				},
				"The Space Family Goblinson — put a +1/+1 counter on it",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}

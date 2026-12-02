package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chicken à la King — Creature — Bird Noble {1}{U}{U}, 2/2 (Unfinity,
// S82 gap7 batch f021):
//
//	"Whenever a 6 is rolled on a six-sided die, put a +1/+1 counter on
//	 each Bird. (You may roll dice only when instructed to.)
//	 Tap an untapped Bird you control: Roll a six-sided die. (Like now.)"
//
// The trigger watches every player's d6, one event per kept die; a
// natural 6 is a 6 on the die (CR 706.2), whatever the instruction added.
// "Each Bird" is every Bird on the battlefield at resolution, whoever
// controls it. The cost taps any untapped Bird its controller has, the
// Chicken included; it is not the {T} symbol, so summoning sickness does
// not stop it (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e4424b0a-3174-495a-8d0a-da1285d21996",
		Name:         "Chicken à la King",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventRollDie},
			Key:     "Chicken à la King — a +1/+1 counter on each Bird",
			AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventRollDie && ev.PlanarFace == "" && ev.Sides == 6 && ev.Amount == 6
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				bird := g.TextReaderForEffect(item).TextSubtype("Bird")
				var birds []game.Card
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.IsCreature() && c.HasSubtype(bird) {
						birds = append(birds, c)
					}
				}
				for _, c := range birds {
					if err := g.AddCounterForEffect(c.InstanceID, game.CounterPlusOne, 1); err != nil {
						return err
					}
				}
				return nil
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap an untapped Bird you control: Roll a six-sided die.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.TapAnUntapped("untapped Bird you control", effects.HasSubtype("Bird")),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.RollDice{Sides: 6, N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

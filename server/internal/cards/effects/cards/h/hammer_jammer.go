package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hammer Jammer — Creature — Goblin Warrior {3}{R}, 0/0 (Unstable, S82 GAP8
// g015, #6479):
//
//	"As this creature enters, roll a six-sided die. This creature enters
//	 with a number of +1/+1 counters on it equal to the result.
//	 Whenever you roll a die, remove all +1/+1 counters from this creature,
//	 then put a number of +1/+1 counters on it equal to the result."
//
// The entry roll is S8-05's (game/entry_roll.go), rolled however it enters,
// before it is on the battlefield, so its own trigger does not see that
// die. The trigger fires once for each die you roll (each kept
// EventRollDie; an ignored roll never happened, CR 706.6) and reads that
// die's result, its natural result plus the instruction's modifier (CR
// 706.2). Rolling the planar die triggers it, but "any effect that refers
// to a numerical result of a die roll ... ignores the rolling of the planar
// die" (CR 706.7), so that trigger does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1325784-47f3-4a47-ae57-1d658525d460",
		Name:         "Hammer Jammer",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.SelfEntersRolling("As this creature enters, roll a six-sided die. It enters with that many +1/+1 counters.",
				game.EntryRoll{Sides: 6, N: 1, Counters: game.CounterPlusOne}),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventRollDie, effects.ByYou,
				"Hammer Jammer — remove all +1/+1 counters from it, then put that many +1/+1 counters on it",
				func(g *game.Game, item *game.StackItem) error {
					c, ok := effects.BattlefieldCardForEffect(g, item.SourceCardID)
					if !ok || item.Trigger == nil || item.Trigger.Event.PlanarFace != "" || effects.SourceIsNewObject(g, item) {
						return nil
					}
					ctx := effects.NewContext(g, item)
					if n := c.Counters[game.CounterPlusOne]; n > 0 {
						if err := (effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: -n}).Apply(ctx); err != nil {
							return err
						}
					}
					if r := item.Trigger.Event.RollResult(); r > 0 {
						return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: r}.Apply(ctx)
					}
					return nil
				}),
		},
	})
}

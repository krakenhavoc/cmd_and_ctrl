package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Inhumaniac — Creature — Brainiac {1}{B}, 1/1 (Unstable, S82 gap7 batch
// f022):
//
//	"At the beginning of your upkeep, roll a six-sided die. On a 3 or 4,
//	 put a +1/+1 counter on this creature. On a 5 or higher, put two +1/+1
//	 counters on it. On a 1, remove all +1/+1 counters from this creature."
//
// A 2 does nothing. A source that has left the battlefield by the time the
// die is settled has no counters to add or remove.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc65cf70-c3aa-4e3c-82c6-260cbdf5f522",
		Name:         "Inhumaniac",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Inhumaniac — roll a six-sided die: 3-4 a +1/+1 counter, 5+ two, 1 remove all +1/+1 counters",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RollDice{Sides: 6, N: 1, Then: inhumaniacRolled}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var inhumaniacRolled = effects.CardTail("dice/inhumaniac", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	self := ctx.Source()
	c, ok := effects.BattlefieldCardForEffect(ctx.Game, self)
	if !ok {
		return nil
	}
	switch r := effects.DiceResult(o); {
	case r >= 5:
		return effects.AddCounter{Target: self, Kind: game.CounterPlusOne, N: 2}.Apply(ctx)
	case r >= 3:
		return effects.AddCounter{Target: self, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
	case r == 1 && c.Counters[game.CounterPlusOne] > 0:
		return effects.AddCounter{Target: self, Kind: game.CounterPlusOne, N: -c.Counters[game.CounterPlusOne]}.Apply(ctx)
	}
	return nil
})

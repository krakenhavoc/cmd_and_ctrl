package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jumbo Imp — Creature — Imp {2}{B}, 0/0 (Unhinged, S82 GAP8 g015, #6479):
//
//	"Flying
//	 As this creature enters, roll a six-sided die. This creature enters
//	 with a number of +1/+1 counters on it equal to the result.
//	 At the beginning of your upkeep, roll a six-sided die and put a number
//	 of +1/+1 counters on this creature equal to the result.
//	 At the beginning of your end step, roll a six-sided die and remove a
//	 number of +1/+1 counters from this creature equal to the result."
//
// The entry roll is S8-05's (game/entry_roll.go): it is rolled however the
// Imp enters, inside the entry window, so the counters are there as it
// arrives (CR 614.1c). The end step removes as many as it has, up to the
// result; at 0/0 it then dies to CR 704.5f.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d27845b2-8bd3-4d29-bbe2-f2b2091d1b61",
		Name:            "Jumbo Imp",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Replacements: []game.ReplacementEffect{
			effects.SelfEntersRolling("As this creature enters, roll a six-sided die. It enters with that many +1/+1 counters.",
				game.EntryRoll{Sides: 6, N: 1, Counters: game.CounterPlusOne}),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Jumbo Imp — roll a six-sided die and put that many +1/+1 counters on it",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RollDice{Sides: 6, N: 1, Then: jumboImpUpkeep}.Apply(effects.NewContext(g, item))
				}),
			effects.AtYourEndStep("Jumbo Imp — roll a six-sided die and remove that many +1/+1 counters from it",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RollDice{Sides: 6, N: 1, Then: jumboImpEndStep}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// jumboImpUpkeep and jumboImpEndStep are the triggers after their die. On-disk
// keys: never renamed, never reused.
var (
	jumboImpUpkeep = effects.CardTail("dice/s82-gap8-g015-jumbo-imp-upkeep", func(ctx *effects.Context, o game.TailOutcome) error {
		n := effects.DiceResult(o)
		if _, ok := effects.BattlefieldCardForEffect(ctx.Game, ctx.Source()); !ok || n <= 0 {
			return nil
		}
		return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: n}.Apply(ctx)
	})
	jumboImpEndStep = effects.CardTail("dice/s82-gap8-g015-jumbo-imp-end-step", func(ctx *effects.Context, o game.TailOutcome) error {
		c, ok := effects.BattlefieldCardForEffect(ctx.Game, ctx.Source())
		if !ok {
			return nil
		}
		n := min(effects.DiceResult(o), c.Counters[game.CounterPlusOne])
		if n <= 0 {
			return nil
		}
		return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: -n}.Apply(ctx)
	})
)

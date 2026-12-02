package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Strategy, Schmategy — Sorcery {1}{R} (Unfinity, S82 gap7 batch f023):
//
//	"Roll a six-sided die. Strategy, Schmategy has the indicated effect.
//	 1 — Do nothing.
//	 2 — Destroy all artifacts.
//	 3 — Destroy all lands.
//	 4 — Strategy, Schmategy deals 3 damage to each creature and each
//	     player.
//	 5 — Each player discards their hand and draws seven cards.
//	 6 — Repeat this process two more times."
//
// The tail carries how many processes are still owed (TailN), counting the
// one that just rolled: a 6 owes two more on top of any already owed, and
// each finished process rolls again while any are owed. Rolls are
// independent, so running the repeats in a row is the same sequence of
// rolls and effects as running each repeat's own repeats first.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b02fc38-d155-4bde-b8c3-e3b92975cfc5",
		Name:         "Strategy, Schmategy",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 3}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.RollDice{Sides: 6, N: 1, Then: strategySchmategyRolled, TailN: 1}.Apply(ctx)
		},
	})
}

func init() {
	strategySchmategyRolled = effects.CardTail("dice/strategy-schmategy", func(ctx *effects.Context, o game.TailOutcome) error {
		if len(o.Rolls) == 0 {
			return nil
		}
		owed := o.Tail.N - 1
		switch effects.DiceResult(o) {
		case 2:
			if err := (effects.DestroyAllMatching{Match: effects.Artifact()}).Apply(ctx); err != nil {
				return err
			}
		case 3:
			if err := (effects.DestroyAllMatching{Match: effects.Land()}).Apply(ctx); err != nil {
				return err
			}
		case 4:
			if err := effects.DamageEachMatchingAndEachPlayerThen(ctx, effects.Creature(), 3, game.KeyedTail{}); err != nil {
				return err
			}
		case 5:
			if err := effects.WheelOfFortuneResolve(ctx.Item, ctx); err != nil {
				return err
			}
		case 6:
			owed += 2
		}
		if owed <= 0 {
			return nil
		}
		return effects.RollDice{Sides: 6, N: 1, Then: strategySchmategyRolled, TailN: owed}.Apply(ctx)
	})
}

// strategySchmategyRolled is set in init: the tail repeats the process, so it names itself.
var strategySchmategyRolled game.TailRef

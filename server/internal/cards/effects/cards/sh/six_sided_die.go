package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Six-Sided Die — Instant {2}{B} (Unfinity, S82 gap7 f025):
//
//	"Choose target creature. Roll a six-sided die.
//	 1 — It has base toughness 1 until end of turn.
//	 2 — Put two -1/-1 counters on it.
//	 3 — Six-Sided Die deals 3 damage to it and you gain 3 life.
//	 4 — It gets -4/-4 until end of turn.
//	 5 — Destroy it.
//	 6 — Exile it."
//
// The target is chosen on cast; the die is rolled as the spell resolves
// through the one dice door and the results table is its tail (CR 706.3a:
// a result with a modifier reads the sum). A creature that is gone or no
// longer a legal target when the spell would resolve fizzles before the roll
// (CR 608.2b), so the die is never rolled for nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82185e99-903d-4b18-8ff9-fb4f95ff17fc",
		Name:         "Six-Sided Die",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.RollDice{Sides: 6, N: 1, Then: sixSidedDieRolled}.Apply(ctx)
		},
	})
}

// sixSidedDieRolled is the results table. An on-disk key.
var sixSidedDieRolled = effects.CardTail("dice/six-sided-die-table", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	target := effects.FirstLegalBattlefieldTarget(ctx)
	if target == uuid.Nil {
		return nil
	}
	switch effects.DiceResult(o) {
	case 1:
		return effects.UntilEndOfTurn(ctx, target, nil, "Six-Sided Die — base toughness 1 until end of turn", game.SetBaseToughnessMod(1))
	case 2:
		return effects.AddCounter{Target: target, Kind: game.CounterMinusOne, N: 2}.Apply(ctx)
	case 3:
		if err := (effects.DealDamage{Source: ctx.Source(), Target: target, Amount: 3}).Apply(ctx); err != nil {
			return err
		}
		return effects.GainLife{Amount: 3}.Apply(ctx)
	case 4:
		return effects.BoostUntilEOT{Target: target, Power: -4, Toughness: -4, Label: "Six-Sided Die — -4/-4 until end of turn"}.Apply(ctx)
	case 5:
		return effects.DestroyTarget{Target: target}.Apply(ctx)
	case 6:
		return effects.ExileTarget{Target: target}.Apply(ctx)
	}
	return nil
})

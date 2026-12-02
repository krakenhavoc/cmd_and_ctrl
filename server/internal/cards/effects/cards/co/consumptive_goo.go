package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Consumptive Goo — Creature — Ooze {B}{B}, 1/1 (Scourge, S82 older-set gap
// d026, #5608):
//
//	"{2}{B}{B}: Target creature gets -1/-1 until end of turn. Put a +1/+1
//	 counter on this creature."
//
// One activated ability: the shrink on the target, then the counter on the Goo
// as it resolves. If the target is illegal the whole ability does nothing
// (CR 608.2b); the counter goes on only while the Goo is still the same object.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4bbfa49e-4460-439e-8f31-2e54316fbb5f",
		Name:         "Consumptive Goo",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{B}{B}: Target creature gets -1/-1 until end of turn. Put a +1/+1 counter on this creature.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.HarmUntilEOT(0, -1, -1))},
			Cost:    effects.ManaCost("{2}{B}{B}"),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				if err := (effects.BoostUntilEOT{Target: id, Power: -1, Toughness: -1, Label: "Consumptive Goo — -1/-1"}).Apply(ctx); err != nil {
					return err
				}
				if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				return effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
			},
		}},
	})
}

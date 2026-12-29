package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Poultrygeist — Creature — Bird Spirit {2}{B}, 1/1 (Unstable, S82 gap7
// batch f022):
//
//	"Flying
//	 Whenever a creature dies, you may roll a six-sided die. If you roll a
//	 1, sacrifice this creature. Otherwise, put a +1/+1 counter on this
//	 creature."
//
// The "you may" is asked as the trigger resolves (CR 603.5). It triggers
// for any creature dying, including the Poultrygeist itself, which then
// has nothing to sacrifice or grow.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "76407853-7103-4010-b198-33a04ece7b23",
		Name:            "Poultrygeist",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.Optional(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, died := effects.DiedCreature(ev, g)
				return died
			}, "Poultrygeist — you may roll a six-sided die: on a 1 sacrifice this creature, otherwise a +1/+1 counter",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RollDice{Sides: 6, N: 1, Then: poultrygeistRolled}.Apply(effects.NewContext(g, item))
				}), "Poultrygeist — roll a six-sided die?")),
		},
	})
}

var poultrygeistRolled = effects.CardTail("dice/poultrygeist", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	self := ctx.Source()
	if _, ok := effects.BattlefieldCardForEffect(ctx.Game, self); !ok {
		return nil
	}
	if effects.DiceResult(o) == 1 {
		return effects.SacrificePermanent{Target: self}.Apply(ctx)
	}
	return effects.AddCounter{Target: self, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
})

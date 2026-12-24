package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Dynamo — Creature — Goblin Mutant {5}{R}{R}, 4/4 (Legions, S82 OLD gap
// batch d033, #5609):
//
//	"{T}: This creature deals 1 damage to any target.
//	 {X}{R}, {T}, Sacrifice this creature: It deals X damage to any target."
//
// Two tap abilities, so summoning sickness applies to both (CR 302.6). X is
// announced with the second and read as it resolves; the Dynamo is gone by then
// and is still the damage source as it last existed (CR 113.7a, 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "381fdb36-2467-421c-8b89-419d14955175",
		Name:         "Goblin Dynamo",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: This creature deals 1 damage to any target.",
				Purpose: effects.WithRiders(effects.ForTargets(effects.DamageToTarget(0, 1)), game.Purpose{Answers: game.AnswerRemove}),
				Cost:    effects.TapCost(),
				Targets: effects.TargetAny(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.SourceDealsComputedDamageToEachLegalTarget(func(*effects.Context) int { return 1 })(g, item)
				},
			},
			{
				Label:   "{X}{R}, {T}, Sacrifice this creature: It deals X damage to any target.",
				Purpose: game.Purpose{Answers: game.AnswerRemove},
				Cost:    effects.Plus(effects.ManaCost("{X}{R}"), effects.TapCost(), effects.SacrificeThis()),
				Targets: effects.TargetAny(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.SourceDealsComputedDamageToEachLegalTarget(func(ctx *effects.Context) int { return ctx.X() })(g, item)
				},
			},
		},
	})
}

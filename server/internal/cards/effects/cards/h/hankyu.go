package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hankyu — Artifact — Equipment {1} (Champions of Kamigawa, #5603):
//
//	"Equipped creature has "{T}: Put an aim counter on Hankyu" and "{T},
//	Remove all aim counters from Hankyu: This creature deals damage to any
//	target equal to the number of aim counters removed this way."
//	Equip {4}"
//
// Both abilities are granted to the equipped creature (ADR 0093). The first
// puts its counter on the grantor, the Hankyu whose grant the row is
// (Context.Grantor), if it is still on the battlefield. The second's cost
// removes every aim counter from that Hankyu (CounterRemovalCost.Grantor), so
// a creature carrying two Hankyus fires each from its own counters, and the
// damage is the count removed as the cost was paid (CR 601.2h), dealt by the
// creature.
func init() {
	const grant = "hankyu/aim"
	effects.Register(effects.Spec{
		OracleID:     "940909b2-f59e-4f87-a119-675efd60a5bc",
		Name:         "Hankyu",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{
				{
					Label:   "{T}: Put an aim counter on Hankyu.",
					Cost:    effects.TapCost(),
					Purpose: game.Purpose{Answers: game.AnswerValue},
					Effect: func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						bow := ctx.Grantor()
						if !effects.OnBattlefield(g, bow) {
							return nil
						}
						return effects.AddCounter{Target: bow, Kind: "aim", N: 1}.Apply(ctx)
					},
				},
				{
					Label:   "{T}, Remove all aim counters from Hankyu: This creature deals damage to any target equal to the number of aim counters removed this way.",
					Cost:    effects.Plus(effects.TapCost(), effects.RemoveAllCountersFromGrantor("aim")),
					Targets: effects.TargetAny(),
					Purpose: game.Purpose{Answers: game.AnswerRemove},
					Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
						n := ctx.CountersRemoved()
						targets := ctx.LegalTargets()
						if n <= 0 || len(targets) == 0 {
							return nil
						}
						return effects.DealDamage{Source: ctx.Item.SourceCardID, Target: targets[0].ID, Amount: n}.Apply(ctx)
					})),
				},
			},
			Text: "{T}: Put an aim counter on Hankyu.\n{T}, Remove all aim counters from Hankyu: This creature deals damage to any target equal to the number of aim counters removed this way.",
		}},
		Static:    []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{4}")},
	})
}

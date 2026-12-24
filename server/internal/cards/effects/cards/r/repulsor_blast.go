package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Repulsor Blast — {3}{R} Sorcery:
//
//	"Teamwork 2 (As an additional cost to cast this spell, you may tap
//	 any number of creatures you control with total power 2 or more.)
//	 Repulsor Blast deals 5 damage to target creature. If this spell was
//	 cast using teamwork, it also deals 2 damage to that creature's
//	 controller."
//
// #1703's plainest teamwork card. "That creature's controller" is read
// as the spell resolves, before the 5 damage is dealt — the creature is
// still on the battlefield then, and a controller read after a lethal
// hit would find it in a graveyard. No simplification.
// repulsorBlastRecord files the controller of the creature hit, read before the damage.
const repulsorBlastRecord = "repulsor-blast/controller"

func init() {
	effects.Register(effects.Spec{
		OracleID:      "150f920c-c942-4feb-824f-79dd9b531687",
		Name:          "Repulsor Blast",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.Teamwork(2)},
		Targets:       effects.TargetCreature("target creature"),
		Purpose:       effects.DamagingUntargetedPlayer(effects.ForTargets(effects.DamageToTarget(0, 5))),
		// The damage to its controller waits for a prompt the first damage asks (a CR 616
		// order; CR 608.2c, #4155). The controller is read before the creature can die.
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				t, ok := ctx.ClauseTarget(0)
				if !ok {
					return nil
				}
				if victim, found := ctx.Game.LookupCardForEffect(t.ID); found {
					ctx.RecordStep(repulsorBlastRecord, []uuid.UUID{victim.Controller})
				}
				return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 5}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				owners := ctx.StepRecord(repulsorBlastRecord).IDs
				if len(owners) == 0 || !ctx.UsedTeamwork() {
					return nil
				}
				return effects.DealDamage{Source: ctx.Source(), Target: owners[0], Amount: 2}.Apply(ctx)
			}),
		),
	})
}

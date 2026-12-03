package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Really Epic Punch — Sorcery {1}{G} (Unstable, #6479 f155):
//
//	"Target creature you control gets +2/+2 if it's a host or has augment.
//	 Then it fights target creature you don't control."
//
// Ruthless Predation's shape: slot 0 is your creature, slot 1 the opposing
// one. The pump is its own step, so the fight reads the boosted power (CR
// 608.2c), and it applies only to a host or a creature with augment, judged
// as the spell resolves. Both targets are re-checked as it resolves; if
// either is no longer legal the fight does not happen (CR 701.14b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ff5cca8e-302f-47a3-8df8-fa3c04bd5c73",
		Name:         "Really Epic Punch",
		Completeness: effects.CompletenessFull,
		Targets: effects.Clauses(
			effects.TargetCreature("target creature you control", effects.YouControl()),
			effects.TargetCreature("target creature you don't control", effects.OpponentControls()),
		),
		Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				t, ok := ctx.ClauseTarget(0)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				c, ok := ctx.Game.LookupCardForEffect(t.ID)
				if !ok || !effects.F155HostOrHasAugment(c) {
					return nil
				}
				return effects.BoostUntilEOT{Target: t.ID, Power: 2, Toughness: 2, Label: "Really Epic Punch — +2/+2 until end of turn"}.Apply(ctx)
			}),
			effects.Instruction(effects.FightTargetClauses),
		),
	})
}

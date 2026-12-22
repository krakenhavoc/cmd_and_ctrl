package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hammer Helper — Sorcery {3}{R} (Unstable, S82 gap7 f027):
//
//	"Gain control of target creature until end of turn. Untap that creature
//	 and roll a six-sided die. Until end of turn, it gains haste and gets
//	 +X/+0, where X is the result."
//
// Control changes first and the creature untaps, then the die is rolled; the
// haste and +X/+0 are the roll's tail and ride the target as carried data. A
// creature that has left by then gets neither.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fb9d7439-2108-4407-9c85-943efe71b106",
		Name:         "Hammer Helper",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.ForTargets(effects.ThreatensTarget(0)),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			target := effects.FirstLegalBattlefieldTarget(ctx)
			if target == uuid.Nil {
				return nil
			}
			if err := (effects.GainControl{Target: target, Label: "Hammer Helper — gain control until end of turn"}).Apply(ctx); err != nil {
				return err
			}
			if err := (effects.UntapTarget{Target: target}).Apply(ctx); err != nil {
				return err
			}
			return effects.RollDice{Sides: 6, N: 1, Then: hammerHelperRolled, TailCarry: []uuid.UUID{target}}.Apply(ctx)
		},
	})
}

// hammerHelperRolled is the haste and the +X/+0. An on-disk key.
var hammerHelperRolled = effects.CardTail("dice/hammer-helper-rolled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	target := o.Tail.Carry[0]
	if !effects.OnBattlefield(ctx.Game, target) {
		return nil
	}
	if err := (effects.GrantKeywordUntilEOT{Target: target, Keywords: []string{"haste"}, Label: "Hammer Helper — haste"}).Apply(ctx); err != nil {
		return err
	}
	return effects.BoostUntilEOT{Target: target, Power: effects.DiceResult(o), Label: "Hammer Helper — +X/+0 until end of turn"}.Apply(ctx)
})

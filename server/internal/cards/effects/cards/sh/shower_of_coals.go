package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shower of Coals — Sorcery {3}{R}{R} (Odyssey, #5613):
//
//	"Shower of Coals deals 2 damage to each of up to three targets.
//	 Threshold — Shower of Coals deals 4 damage to each of those permanents
//	 and/or players instead if there are seven or more cards in your graveyard."
//
// Up to three targets of any kind, each dealt the same amount in one instance as
// the spell resolves, to the targets still legal then. Threshold is read as the
// spell resolves (the spell is not in the graveyard yet), four instead of two.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "08261613-1af3-4bd7-9a4d-a366fd508d5f",
		Name:         "Shower of Coals",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny().WithCount(0, 3),
		Purpose:      effects.WithEmptyWithoutTargets(effects.ForTargets(game.TargetPurpose{Slot: 0, Damage: 2})),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			amount := 2
			if effects.FraThresholdMet(ctx.Game, ctx.Controller()) {
				amount = 4
			}
			legal := ctx.LegalTargets()
			if len(legal) == 0 {
				return nil
			}
			return ctx.Game.DamageInstanceForEffect(func() error {
				for _, t := range legal {
					if err := (effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: amount}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			})
		},
	})
}

package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Static Discharge — Sorcery {1}{R} (Jumpstart: Historic Horizons; S82
// GAP7 batch f188, #6479):
//
//	"Starting intensity 3
//	 This sorcery deals damage equal to its intensity to any target. Then
//	 cards you own named Static Discharge intensify by 1."
//
// Intensity is seam S7-14 (game/intensity.go): the spell's own intensity
// as it resolves, then every Static Discharge its controller owns in
// every zone intensifies, this one (still on the stack) included, so it
// goes to the graveyard one higher.
//
// No simplification.
func init() {
	const name = "Static Discharge"
	effects.Register(effects.Spec{
		OracleID:          "cdbe8211-1d52-4857-8ed8-134a46095168",
		Name:              name,
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(3),
		Targets:           effects.TargetAny(),
		Purpose:           effects.ForTargets(effects.DamageToTarget(0, 3)),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if t, ok := effects.FirstLegalTarget(ctx); ok {
				if err := (effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: effects.SourceIntensity(ctx)}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.IntensifyOwnedNamed{Name: name, N: 1}.Apply(ctx)
		},
	})
}

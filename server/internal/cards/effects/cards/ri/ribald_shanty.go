package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ribald Shanty — Instant — Chorus {R} (Alchemy: The Lost Caverns of
// Ixalan; S82 GAP7 batch f189, #6479):
//
//	"Starting intensity 2
//	 Ribald Shanty deals damage equal to its intensity to target creature
//	 or planeswalker.
//	 All Chorus cards you own intensify by 1."
//
// Intensity is seam S7-14 (game/intensity.go): the damage is the spell's
// intensity as it resolves, then every Chorus card you own in every zone,
// this one included, intensifies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "aab3b43f-dea4-42c6-abaa-55b3a914259a",
		Name:              "Ribald Shanty",
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(2),
		Targets:           effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
		Purpose:           effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 2)), game.AnswerRemove),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if t, ok := effects.FirstLegalTarget(ctx); ok {
				if err := (effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: effects.SourceIntensity(ctx)}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.IntensifyOwnedWithSubtype{Subtype: "Chorus", N: 1}.Apply(ctx)
		},
	})
}

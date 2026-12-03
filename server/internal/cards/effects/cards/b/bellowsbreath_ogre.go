package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bellowsbreath Ogre — Artifact Creature — Ogre Shaman {2}{R}, 3/3
// (Alchemy: Kamigawa; S82 GAP7 batch f189, #6479):
//
//	"Starting intensity 1
//	 Whenever this creature attacks, it deals damage equal to its intensity
//	 to any target. Then this creature intensifies by 1."
//
// Intensity is seam S7-14 (game/intensity.go). The damage is the Ogre's
// intensity as the trigger resolves; the Ogre intensifies only while it
// is still the creature that attacked (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "7eb3d5af-c455-441b-9b8c-1bce45ea4b46",
		Name:              "Bellowsbreath Ogre",
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(1),
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverThisAttacks("Bellowsbreath Ogre — it deals damage equal to its intensity to any target, then it intensifies by 1",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if t, ok := effects.FirstLegalTarget(ctx); ok {
						if err := (effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: effects.SourceIntensity(ctx)}).Apply(ctx); err != nil {
							return err
						}
					}
					return effects.IntensifySelf{N: 1}.Apply(ctx)
				}), effects.TargetAny()),
		},
	})
}

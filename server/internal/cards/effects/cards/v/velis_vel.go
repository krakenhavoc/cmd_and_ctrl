package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Velis Vel — Plane — Lorwyn (Planechase Anthology):
//
//	"Each creature gets +1/+1 for each other creature on the battlefield
//	 that shares at least one creature type with it. (For example, if two
//	 Elemental Shamans and an Elemental Spirit are on the battlefield,
//	 each gets +2/+2.)
//	 Whenever chaos ensues, target creature gains all creature types
//	 until end of turn."
//
// Coat of Arms's static, read from the face-up plane (CR 901.7); a
// changeling shares a type with every creature that has one (CR 702.73a), so
// the chaos ability's all-types grant is counted by the same static.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1c4e174e-19fb-4c0a-b762-ef6d927392c9",
		Name:         "Velis Vel",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.EachCreatureGetsPerOtherSharingAType()},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("Velis Vel — target creature gains all creature types until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.GrantAllCreatureTypesUntilEOT{Target: t, Label: "Velis Vel — all creature types until end of turn"}.Apply(ctx)
				}),
				effects.TargetCreature("target creature")),
		},
	})
}

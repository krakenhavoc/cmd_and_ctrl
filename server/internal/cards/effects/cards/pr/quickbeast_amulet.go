package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Quickbeast Amulet — Artifact — Equipment {G}{W} (Alchemy: Aetherdrift;
// S82 GAP7 batch f188, #6479):
//
//	"Starting intensity 0
//	 Equipped creature gets +X/+X, where X is this Equipment's intensity.
//	 Whenever a creature you control enters, this Equipment intensifies by
//	 X, where X is that creature's power.
//	 Equip {2}"
//
// Intensity is seam S7-14 (game/intensity.go). The pump is Bonehoard's
// PumpAttachedPer over the Amulet's intensity. The enters trigger reads
// the creature's power as it resolves, or as it last existed on the
// battlefield (CR 608.2h); a power of 0 or less intensifies nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "b1e650eb-aa18-4fda-bb8d-9c60ffc9d136",
		Name:              "Quickbeast Amulet",
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(0),
		Static: []game.StaticAbility{
			effects.PumpAttachedPer(1, 1, func(_ *game.Game, source *game.Card) int {
				n, _ := game.IntensityOf(source)
				return n
			}),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.CreatureEnteredUnderYourControl,
				"Quickbeast Amulet — this Equipment intensifies by that creature's power",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					info, ok := ctx.TriggeringPermanent()
					if !ok {
						return nil
					}
					return effects.IntensifySelf{N: info.Power}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}

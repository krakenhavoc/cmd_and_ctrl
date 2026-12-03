package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mycelic Ballad — Sorcery — Chorus {3}{B} (Alchemy: The Lost Caverns of
// Ixalan; S82 GAP7 batch f189, #6479):
//
//	"Starting intensity 2
//	 Each player sacrifices X creatures and you gain X life, where X is
//	 this spell's intensity.
//	 All Chorus cards you own intensify by 1."
//
// Intensity is seam S7-14 (game/intensity.go). X is read as the spell
// resolves; each player sacrifices X creatures (Tectonic Break's edict,
// each choosing their own, CR 701.21a), you gain X life, then every
// Chorus card you own in every zone, this one included, intensifies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "c271c1c2-d7b8-4aef-9bd4-59d641afd595",
		Name:              "Mycelic Ballad",
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(2),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			x := effects.SourceIntensity(ctx)
			if x > 0 {
				ctx.Game.PlayersSacrificeForEffect(ctx.Source(), effects.S82OldB475SeatsOwing(ctx.Game, x),
					effects.SacrificeSpec("a creature", effects.Creature()), "Mycelic Ballad — sacrifice X creatures")
				if err := (effects.GainLife{Player: item.Controller, Amount: x}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.IntensifyOwnedWithSubtype{Subtype: "Chorus", N: 1}.Apply(ctx)
		},
	})
}

package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Colossal Chorus — Sorcery — Chorus {6}{G}{G} (Alchemy: The Lost Caverns
// of Ixalan; S82 GAP7 batch f188, #6479):
//
//	"Starting intensity 2
//	 Conjure X cards named Colossal Dreadmaw onto the battlefield, where X
//	 is this spell's intensity.
//	 All Chorus cards you own intensify by 1."
//
// Intensity is seam S7-14 (game/intensity.go); conjure is ADR 0099's
// (Colossal Dreadmaw has a conjurable record). X is read as the spell
// resolves; then every Chorus card you own in every zone, this one
// included, intensifies.
//
// No simplification.
func init() {
	const name = "Colossal Chorus"
	dreadmaw := effects.CheckConjure(name, effects.Conjure{Names: []string{"Colossal Dreadmaw"}, Zone: game.ZoneBattlefield})
	effects.Register(effects.Spec{
		OracleID:          "8e4d8bf5-2b67-4ef8-b83d-2324070d7d49",
		Name:              name,
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(2),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if x := effects.SourceIntensity(ctx); x > 0 {
				c := dreadmaw
				c.Names = nil
				for range x {
					c.Names = append(c.Names, "Colossal Dreadmaw")
				}
				if err := c.Apply(ctx); err != nil {
					return err
				}
			}
			return effects.IntensifyOwnedWithSubtype{Subtype: "Chorus", N: 1}.Apply(ctx)
		},
	})
}

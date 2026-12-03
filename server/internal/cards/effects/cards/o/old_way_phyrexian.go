package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Old Way Phyrexian — Creature — Phyrexian Cleric {2}{B}, 2/2 (Unknown Event,
// S82 gap7 f065, #6479):
//
//	"Infect
//	 Creatures you control with toxic lose toxic and gain infect."
//
// One layer-6 static: each creature you control that has any toxic ability
// loses every one of them (the keyword, whatever its N) and gains infect. It
// is decided per object on the characteristic being built, so a toxic grant
// that arrives earlier in the layer is replaced too.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0190a71b-93cc-4052-9cc6-b0019ea14d26",
		Name:         "Old Way Phyrexian",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Creatures you control with toxic lose toxic and gain infect.",
			Layer:     game.Layer6Ability,
			AppliesTo: effects.B16CreaturesYouControl,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				kept := c.Abilities[:0:0]
				had := false
				for _, a := range c.Abilities {
					if _, ok := game.ToxicValue(a); ok {
						had = true
						continue
					}
					kept = append(kept, a)
				}
				c.Abilities = kept
				if had {
					c.Abilities = game.AppendKeywordAbility(c.Abilities, "infect")
				}
			},
		}},
	})
}

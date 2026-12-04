package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ormacar, Relic Wraith — Legendary Creature — Elf Wraith {1}{U}{B}, 001/001
// (Mystery Booster playtest 2023, S82 GAP7 batch f237, seam S7-22, #6479):
//
//	"Vigilance, menace, lifelink
//	 Precious (You can have two commanders if the other one is a legendary
//	 noncreature artifact.)
//	 As long as you control your Precious, Ormacar gets +X/+X, where X is
//	 the mana value of your Precious."
//
// Its printed power and toughness are 001, the number one. Precious is a
// deck-construction rule (CR 903.3a): the deck checker pairs Ormacar with a
// legendary noncreature artifact as the second commander
// (deck/commander_variants.go). "Your Precious" is that other commander, so
// it exists only while Ormacar is its owner's commander, and "you" is its
// owner in control of it; the bonus is on while the Precious is on the
// battlefield under the same control, sized by the Precious's mana value as
// the layer pass reads it (CR 613.4c, a layer 7c modification).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "db957d57-d36d-4d7b-92ae-5a1385a1be97",
		Name:            "Ormacar, Relic Wraith",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance", "menace", "lifelink"},
		Static: []game.StaticAbility{{
			Label:    "As long as you control your Precious, Ormacar gets +X/+X, where X is the mana value of your Precious.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.SelfOnly(target, g, source) && effects.OtherCommanderInPlay(g, source) != nil
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				if precious := effects.OtherCommanderInPlay(g, source); precious != nil {
					c.Power += precious.ManaValue()
					c.Toughness += precious.ManaValue()
				}
			},
		}},
	})
}

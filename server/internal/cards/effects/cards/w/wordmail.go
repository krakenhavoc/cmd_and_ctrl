package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wordmail — Enchantment — Aura {W} (Unhinged, #6479 f163):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+1 for each word in its name."
//
// A word is a run of characters between spaces, so "Urza's" and "Stone-Cold"
// are one each. The count reads the enchanted creature's name as the layers
// before it left it (CR 201.2), so a creature that becomes a copy of a
// longer-named one grows at once.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c0c252a5-bab9-4988-9eb3-e2f1fb7e328f",
		Name:         "Wordmail",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{{
			Label:     "Enchanted creature gets +1/+1 for each word in its name.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.AttachedToSource,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				n := effects.WordsInName(c.Name)
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}

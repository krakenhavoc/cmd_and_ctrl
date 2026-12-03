package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rampaging Ursaguana — Creature — Bear Lizard Mutant {4}{G}{G}, 4/4
// (Alchemy: Murders at Karlov Manor, S82 GAP7 f098, #6479):
//
//	"Trample, ward {2}, haste
//	 Rampaging Ursaguana gets +2/+2 for each time this creature attacked this
//	 game.
//	 Disguise {2}{G}{G} (You may cast this card face down for {3} as a 2/2
//	 creature with ward {2}. Turn it face up any time for its disguise cost.)"
//
// The count is Card.TimesAttacked (game/attacks_this_game.go): once per attack
// declaration of this object, from the moment it entered the battlefield, so a
// flickered or turned-up-and-down creature counts the attacks of its current
// object only (CR 400.7); turning it face up keeps the same object and its
// count. The bonus is a layer 7c modification read on every recompute, which
// the count invalidates. Face down it has no abilities (CR 708.2a). Ward {2}
// is the shared ward trigger and disguise the shared alternative cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "46e57f8f-e742-4913-b19e-80f57623ce38",
		Name:             "Rampaging Ursaguana",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"trample", "haste"},
		AlternativeCosts: []game.AlternativeCost{effects.Disguise("{2}{G}{G}")},
		Static: []game.StaticAbility{{
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			// Judged anew as an attack is declared (the layer listener).
			DependsOnAttackingStatus: true,
			Label:                    "Rampaging Ursaguana gets +2/+2 for each time this creature attacked this game.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				c.Power += 2 * source.TimesAttacked
				c.Toughness += 2 * source.TimesAttacked
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Rampaging Ursaguana — ward {2}"),
		},
	})
}

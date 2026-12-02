package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Great Forest — Plane — Lorwyn (March of the Machine Commander, S82
// gap7 f004, #6479):
//
//	"Each creature assigns combat damage equal to its toughness rather than
//	 its power.
//	 Whenever chaos ensues, creatures you control get +0/+2 and gain trample
//	 until end of turn."
//
// A plane (ADR 0216 §6). The static marks every creature on the battlefield
// to assign combat damage equal to its toughness even when that is the
// smaller number (Felothar's Characteristic.DamageByToughnessAlways), read
// from the command zone while the plane is face up (CR 901.7); a creature
// whose toughness is 0 or less assigns none (CR 510.1a), and non-combat
// damage still uses power. The
// chaos ability (CR 311.7) pumps and grants trample to the planar
// controller's creatures, the set pinned as it resolves (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8c56bb41-a8d8-4b0f-bbb7-be8466dc9ed1",
		Name:         "The Great Forest",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Layer:     game.Layer6Ability,
			Label:     "Each creature assigns combat damage equal to its toughness rather than its power.",
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() },
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.DamageByToughnessAlways = true
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("The Great Forest — creatures you control get +0/+2 and gain trample until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					yours := effects.And(effects.Creature(), effects.YouControl())
					if err := (effects.BoostUntilEOT{Match: yours, Toughness: 2, Label: "The Great Forest — +0/+2"}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{Match: yours, Keywords: []string{"trample"}, Label: "The Great Forest — trample"}.Apply(ctx)
				}),
		},
	})
}

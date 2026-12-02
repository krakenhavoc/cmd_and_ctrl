package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Brawler — Creature — Goblin Warrior {2}{R}, 2/2 (Fifth Dawn,
// #5604):
//
//	"First strike
//	 This creature can't be equipped."
//
// "Can't be equipped" is the third restriction set's CantBeEquipped bit,
// carried by the creature on itself: an Equipment can't become attached to
// it (equip does nothing, CR 701.3b), and one already attached becomes
// unattached (CR 704.5n).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4abb4fb0-f674-44b5-962c-c66219fb0deb",
		Name:            "Goblin Brawler",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Static: []game.StaticAbility{{
			Label:     "This creature can't be equipped.",
			Layer:     game.Layer6Ability,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.ThirdRestrictions |= game.CantBeEquipped
			},
		}},
	})
}

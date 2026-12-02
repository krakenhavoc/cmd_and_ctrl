package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ancient Ooze — Creature — Ooze {5}{G}{G}, */* (Scourge, S82 older-set gap
// d025, #5608):
//
//	"Ancient Ooze's power and toughness are each equal to the total mana
//	 value of other creatures you control."
//
// A layer 7a characteristic-defining ability summing the mana value of every
// other creature its controller controls, read live on each pass (CR 604.3,
// 208.2); a face-down creature has mana value 0 (CR 708.2a) and a token's is
// that of the creature it copies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2076b2a7-6e07-4b6d-ae17-c1cfd0961022",
		Name:         "Ancient Ooze",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Ancient Ooze's power and toughness are each equal to the total mana value of other creatures you control.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.OldD025TotalManaValueOtherCreaturesYouControl(g, source)
				c.Power, c.Toughness = n, n
			},
		}},
	})
}

package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blended Twistling — Creature — Shapeshifter {2}{G/W}, 2/2 (Unknown Event, S82
// gap batch f052, #6479):
//
//	"Changeling
//	 This creature gets +X/+X, where X is your devotion to hybrid. (Each hybrid
//	 mana symbol in the mana costs of permanents you control counts toward your
//	 devotion to hybrid.)"
//
// A layer 7c modify (CR 613.4c) whose X is counted on every pass, as devotion
// to a color is (CR 700.5): each hybrid mana symbol (CR 107.4e), {G/W}-style
// and {2/W}-style, in the mana cost of every permanent its controller controls,
// this one included, and a face-down permanent has no cost to count.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4cebc0c8-6f89-4b04-8875-2ae3e0667a7c",
		Name:            "Blended Twistling",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"changeling"},
		Static: []game.StaticAbility{{
			Label:     "This creature gets +X/+X, where X is your devotion to hybrid.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.DevotionToHybrid(g, source.Controller)
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}

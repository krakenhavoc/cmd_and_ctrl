package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// People of the Woods — Creature — Human {G}{G}, 1/* (The Dark, S82 OLD b861,
// #5638):
//
//	"People of the Woods's toughness is equal to the number of Forests you
//	control."
//
// Gaea's Liege's layer 7a characteristic-defining ability (CR 604.3,
// 613.4a) counting Forests by effective subtype, the controller's only, with
// the printed 1 power left alone. "Forests" is a word of the card's text
// (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "66e7a760-2b2f-4af9-983c-300c657beaaf",
		Name:         "People of the Woods",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "People of the Woods's toughness is equal to the number of Forests you control.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				c.Toughness = effects.B08LandsWithSubtypeControlled(g, source.Controller, source.TextSubtype("Forest"))
			},
		}},
	})
}

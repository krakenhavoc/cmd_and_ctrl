package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phyrexian Broodstar — Creature — Phyrexian Beast {6}{U}{U}, */* (Unknown
// Event, S82 gap7 f065, #6479):
//
//	"Affinity for Phyrexians
//	 Flying
//	 Phyrexian Broodstar's power and toughness are each equal to the number of
//	 Phyrexians you control."
//
// Affinity (CR 702.41a) over Phyrexians, and a layer-7a characteristic-defining
// ability that counts every Phyrexian permanent its controller controls, itself
// included, read through the layered view.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "00268072-af77-40d2-8d2d-c02426575ee1",
		Name:            "Phyrexian Broodstar",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		SelfCostModifiers: []game.CostModifier{
			effects.AffinityFor("Affinity for Phyrexians", effects.Subtype("Phyrexian")),
		},
		Static: []game.StaticAbility{{
			Label:     "Phyrexian Broodstar's power and toughness are each equal to the number of Phyrexians you control.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := 0
				for _, p := range g.BattlefieldCardsForEffect() {
					if p.Controller == source.Controller && p.HasSubtypeWord("Phyrexian") {
						n++
					}
				}
				c.Power, c.Toughness = n, n
			},
		}},
	})
}

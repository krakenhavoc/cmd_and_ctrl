package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Keldon Warlord — Creature — Human Barbarian {2}{R}{R}, */* (Limited Edition
// Alpha, S82 OLD batch 904, #5642):
//
//	"Keldon Warlord's power and toughness are each equal to the number of
//	 non-Wall creatures you control."
//
// A characteristic-defining ability (CR 604.3, 613.4a), Beast of Burden's shape
// counting the creatures its controller controls that are not Walls (itself
// included, as it is a non-Wall creature).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "acc869f8-dcbe-4d57-baa0-3eef4aceb251",
		Name:         "Keldon Warlord",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Keldon Warlord's power and toughness are each equal to the number of non-Wall creatures you control.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := 0
				for _, p := range g.Battlefield.Cards {
					if p.Controller == source.Controller && p.IsCreature() && !p.HasSubtype(source.TextSubtype("Wall")) {
						n++
					}
				}
				c.Power = n
				c.Toughness = n
			},
		}},
	})
}

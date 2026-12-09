package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// All-Fates Scroll — Artifact {3}:
//
//	"{T}: Add one mana of any color.
//	 {7}, {T}, Sacrifice this artifact: Draw X cards, where X is the
//	 number of differently named lands you control."
//
// X is counted when the ability resolves (after the Scroll has been
// sacrificed, which cannot change the lands). Two lands with the same
// name count once.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cef5361a-a189-4e05-a8b8-fc764aed73b9",
		Name:         "All-Fates Scroll",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "Add one mana of any color",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{7}, {T}, Sacrifice this artifact: Draw X cards, where X is the number of differently named lands you control.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    game.AbilityCost{Tap: true, SacrificeSelf: true, Mana: "{7}"},
			Effect: func(g *game.Game, item *game.StackItem) error {
				var lands []game.Card
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller == item.Controller && c.IsLand() {
						lands = append(lands, c)
					}
				}
				return effects.DrawCards{Player: item.Controller, N: game.DifferentNameCount(lands)}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

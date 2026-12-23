package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Artillery Enthusiast — Creature — Goblin Artificer {R}, 1/2 (Alchemy:
// Neon Dynasty, S82 GAP7 batch f110, #6479):
//
//	"Modified creatures you control have menace.
//	 When Artillery Enthusiast enters, you may discard a card. If you do,
//	 seek a card with mana value equal to that card's mana value."
//
// A modified creature has a counter, an Equipment or an Aura you control
// attached. The discard is optional; the discarded card's mana value is
// read off the card in the graveyard, and the seek (seek.go, seam S7-03)
// takes one card of that value at random.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "43e5050f-e94c-4df5-a4a7-19935724c63f",
		Name:         "Artillery Enthusiast",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Static: []game.StaticAbility{{
			Layer:          game.Layer6Ability,
			Label:          "Modified creatures you control have menace.",
			GrantsKeywords: []string{"menace"}, // #7498, ADR 0242
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller && effects.B07IsModified(g, *target)
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				if !effects.EotHasAbility(c.Abilities, "menace") {
					c.Abilities = append(c.Abilities, "menace")
				}
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.S82F110ArtilleryEnthusiastEnters("Artillery Enthusiast — you may discard a card; if you do, seek a card with mana value equal to its mana value"),
		},
	})
}

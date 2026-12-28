package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wirewood Channeler — Creature — Elf Druid {3}{G} 2/2 (Kaldheim Commander, S82 older-set gap c006, #5506):
//
//	"{T}: Add X mana of any one color, where X is the number of Elves on the
//	 battlefield."
//
// White Lotus Tile's one-colour pick of N mana, with N the Elves on the
// battlefield whoever controls them, counted as the ability is activated and read
// through the layers (a changeling counts; "Elf" is a word of the Channeler's
// text). The Channeler is an Elf itself, so X is at least one while it is on the
// battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8badfd34-9b63-4ada-8012-b8cddaf5b492",
		Name:         "Wirewood Channeler",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{Tap: true},
			ProducedAmount: effects.ProducedOneColor(func(g *game.Game, controller, source uuid.UUID) int {
				elf := "Elf"
				if src, ok := g.LookupCardForEffect(source); ok {
					elf = src.TextSubtype("Elf")
				}
				n := 0
				for _, c := range g.BattlefieldCardsForEffect() {
					if !g.SeesForEffect(controller, &c) {
						continue
					}
					if c.HasSubtype(elf) {
						n++
					}
				}
				return n
			}),
			Label: "Add X mana of any one color (X = Elves on the battlefield)",
		}},
	})
}

package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Birchlore Rangers — Creature — Elf Druid Ranger {G}, 1/1 (Onslaught, #5610):
//
//	"Tap two untapped Elves you control: Add one mana of any color.
//	 Morph {G}"
//
// Baylen's mana ability (CR 605.1a) with Elves for tokens: the cost is a
// tap-others component, not the {T} symbol, so a freshly arrived Elf pays it
// and the Rangers may tap itself as one of the two (it is an Elf). Morph is the
// shared keyword; face down the Rangers has no ability (CR 708.2a).
//
// No simplification.
func init() {
	const tapTwo = "two untapped Elves you control"
	effects.Register(effects.Spec{
		OracleID:         "667c5676-7a18-4fa9-b965-b26797538e23",
		Name:             "Birchlore Rangers",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{G}")},
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{TapOthers: &game.TapOthersCost{
				Count:  2,
				Filter: effects.TargetPermanent(tapTwo, effects.OfCreatureType("Elf")),
				Label:  tapTwo,
			}},
			Produced: "{W|U|B|R|G}",
			Label:    "Add one mana of any color",
		}},
	})
}

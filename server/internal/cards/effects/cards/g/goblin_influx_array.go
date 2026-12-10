package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Influx Array — Enchantment {3}{R} (Alchemy: Dominaria United,
// Arena; S82 gap7 batch f208, #6479):
//
//	"Goblin spells you cast cost {R} less to cast. (If it doesn't require {R},
//	 it costs {1} less to cast.)
//	 At the beginning of your end step, conjure a random card from Goblin
//	 Influx Array's spellbook into your hand."
//
// The reduction is a cost reduction whose Unit is {R} (CR 118.7): a red symbol
// takes one red mana off, a cost with no red takes one generic. It applies to
// Goblin spells (read on the spell's types, as Goblin Warchief's). The end
// step trigger conjures one random card of the S7-18 list (spellbooks.go).
//
// No simplification.
func init() {
	red, err := game.ParseCost("{R}")
	if err != nil {
		panic(err)
	}
	less := effects.CostsLess(1, "Goblin spells you cast cost {R} less to cast.", effects.YourSpell(), effects.SpellOfCreatureType("Goblin"))
	less.Unit = &red
	effects.Register(effects.Spec{
		OracleID:      "ac50acc1-b1dd-45a0-905b-785562488d38",
		Name:          "Goblin Influx Array",
		Completeness:  effects.CompletenessFull,
		CostModifiers: []game.CostModifier{less},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Goblin Influx Array — conjure a random card from Goblin Influx Array's spellbook into your hand",
				effects.Do(effects.ConjureRandomFromSpellbook{Book: effects.CheckSpellbook("Goblin Influx Array"), Zone: game.ZoneHand})),
		},
	})
}

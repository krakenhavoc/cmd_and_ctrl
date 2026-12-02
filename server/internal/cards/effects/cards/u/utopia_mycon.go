package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Utopia Mycon — Creature — Fungus {G}, 0/2 (Future Sight, #5594):
//
//	"At the beginning of your upkeep, put a spore counter on this creature.
//	 Remove three spore counters from this creature: Create a 1/1 green
//	 Saproling creature token.
//	 Sacrifice a Saproling: Add one mana of any color."
//
// Thallid's spore engine, and Phyrexian Altar's sacrifice outlet as a mana
// ability (CR 605.1a: it adds mana and does not target): the Saproling is
// sacrificed as a cost and the mana is the controller's choice of any one
// color.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "492dafd8-0393-4151-845c-d9ca10bda03e",
		Name:         "Utopia Mycon",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.S82OldB853SporeUpkeep("Utopia Mycon")},
		Activated:    []effects.ActivatedAbility{effects.S82OldB853SaprolingRow()},
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{
				SacrificeOther: effects.SacrificeN(1, "a Saproling", effects.HasSubtype("Saproling")).SacrificeOther,
			},
			Produced: "{W|U|B|R|G}",
			Label:    "Sacrifice a Saproling: Add one mana of any color",
			Answers:  game.AnswerSacOutlet,
		}},
	})
}

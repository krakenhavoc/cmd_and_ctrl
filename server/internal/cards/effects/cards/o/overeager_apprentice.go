package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Overeager Apprentice — Creature — Human Minion {2}{B}, 1/2 (Odyssey, S82 gap
// batch d018, #5613):
//
//	"Discard a card, Sacrifice this creature: Add {B}{B}{B}."
//
// A mana ability (CR 605.1a): it has no target and adds mana, so it does not
// use the stack. Lion's Eye Diamond's shape, with one discarded card.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3ea71eed-e1ae-4e28-a4f5-44ff115949f4",
		Name:         "Overeager Apprentice",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Sacrifice: true, DiscardCards: effects.DiscardACard().DiscardCards},
			Produced: "{B}{B}{B}",
			Label:    "Discard a card, Sacrifice this creature: Add {B}{B}{B}.",
		}},
	})
}

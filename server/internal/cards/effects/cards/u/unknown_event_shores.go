package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Unknown Event Shores (Unknown Event playtest card; S82 GAP9 h015, seam
// S9-07):
//
//	When building your deck, choose white, blue, black, red, or green
//	(Circle it to indicate your selection.)
//	{T}: Add one mana of the chosen color.
//	{1}, {T}: Add 1 mana of any color.
//
// The chosen colour is the deck row's choice ("{choice: G}",
// deck/deck_choices.go), stamped on the card (game.Card.DeckChoices).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "625b6f34-50d5-4195-96a2-2b03ecfa534f",
		Name:         "Unknown Event Shores",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			{
				Cost:         effects.ManaAbilityCost{Tap: true},
				ProducedFunc: effects.ProducedDeckChoiceColors(),
				Label:        "Add one mana of the chosen color",
			},
			{
				Cost:     effects.ManaAbilityCost{Tap: true, Mana: "{1}"},
				Produced: "{W|U|B|R|G}",
				Label:    "Add one mana of any color",
			},
		},
	})
}

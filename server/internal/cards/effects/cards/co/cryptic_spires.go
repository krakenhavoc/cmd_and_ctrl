package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cryptic Spires (The List playtest card, plst; S82 GAP9 h014, seam S9-07):
//
//	As you create your deck, circle two of the colors below.
//	This land enters tapped.
//	{T}: Add one mana of either of the circled colors.
//
// The circled colours are the deck row's choice ("{choice: W, U}",
// deck/deck_choices.go), which the deck checker requires and the importer
// stamps on the card (game.Card.DeckChoices). The tap ability is one
// ability with a two-colour pick.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6d6a25fb-0432-4c7d-b0e6-e787ddc71218",
		Name:         "Cryptic Spires",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			ProducedFunc: effects.ProducedDeckChoiceColors(),
			Label:        "Add one mana of either of the circled colors",
		}},
	})
}

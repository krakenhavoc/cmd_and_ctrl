package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gem Bazaar — Land (Astral, digital):
//
//	"When Gem Bazaar comes into play, choose a random color.
//	 {T}: Add to your mana pool one mana of the color last chosen. Then
//	 choose a random color."
//
// The colour is one of white, blue, black, red or green drawn from the keyed
// pick stream (game.ChooseRandomColorForEffect) and kept where a chosen
// colour is kept, so the tile shows it and a restore replays it. The mana
// ability adds one mana of the colour held when it is activated; its rider
// then draws the next colour, inside the same mana ability (CR 605.3b). Until
// the enter trigger has resolved there is no colour and the ability adds
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cef33af2-b40d-4c65-9b6b-59c5175ea516",
		Name:         "Gem Bazaar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Gem Bazaar — choose a random color", func(g *game.Game, item *game.StackItem) error {
				return effects.OldF090ChooseRandomColor(g, item.Controller, item.SourceCardID)
			}),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			ProducedFunc: effects.ProducedChosenColor(),
			Rider: func(g *game.Game, controller, source uuid.UUID) error {
				return effects.OldF090ChooseRandomColor(g, controller, source)
			},
			Label: "{T}: Add one mana of the color last chosen. Then choose a random color.",
		}},
	})
}

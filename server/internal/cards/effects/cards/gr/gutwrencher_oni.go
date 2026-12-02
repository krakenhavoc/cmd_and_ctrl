package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gutwrencher Oni — Creature — Demon Spirit {3}{B}{B}, 5/4 (Champions of
// Kamigawa, #5603):
//
//	"Trample
//	 At the beginning of your upkeep, discard a card if you don't control an
//	 Ogre."
//
// Rotting Regisaur's upkeep discard behind a check made as the ability
// resolves (the "if" does not directly follow the trigger condition, so it is
// not an intervening "if", CR 603.4): an Ogre among the permanents its
// controller controls, through the layers, stops the discard. The discard is
// the controller's choice; an empty hand discards nothing (CR 701.9a).
//
// No simplification.
func init() {
	const label = "Gutwrencher Oni — discard a card if you don't control an Ogre"
	effects.Register(effects.Spec{
		OracleID:        "73af8406-4447-41b2-9cec-1b471759f09c",
		Name:            "Gutwrencher Oni",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(label, func(g *game.Game, item *game.StackItem) error {
				// "Ogre" is a word of this card's text (CR 612.2).
				if effects.ControlsA(g.TextReaderForEffect(item).TextSubtype("Ogre"))(g, item.Controller) {
					return nil
				}
				g.QueueDiscardChoiceForEffect(game.DiscardPrompt{Player: item.Controller, Source: item.SourceCardID, N: 1,
					Question: "Gutwrencher Oni — discard a card"})
				return nil
			}),
		},
	})
}

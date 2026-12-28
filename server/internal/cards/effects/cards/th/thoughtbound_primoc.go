package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thoughtbound Primoc — Creature — Bird Beast {2}{R}, 2/3 (Onslaught, S82, #5610):
//
//	"Flying
//	 At the beginning of your upkeep, if a player controls more Wizards than
//	 each other player, the player who controls the most Wizards gains control
//	 of this creature."
//
// An intervening "if" (CR 603.4), checked as the upkeep begins and again as the
// trigger resolves, about the whole table: one player controls strictly more
// Wizards than every other player (a tie for the most is no one). That player,
// read as the trigger resolves, gains control for good (CR 611.2a), unless the
// Primoc is no longer the object that triggered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "abedc360-e1dc-46ca-9ea6-5bb154ece547",
		Name:            "Thoughtbound Primoc",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("a player controls more Wizards than each other player",
				func(g *game.Game, controller uuid.UUID) bool {
					return effects.PlayerWithMostPermanentsOfType(g, controller, "Wizard") != uuid.Nil
				},
				effects.AtYourUpkeep("Thoughtbound Primoc — the player who controls the most Wizards gains control of it",
					func(g *game.Game, item *game.StackItem) error {
						winner := effects.PlayerWithMostPermanentsOfType(g, item.Controller, "Wizard")
						if winner == uuid.Nil || effects.SourceIsNewObject(g, item) || !effects.OnBattlefield(g, item.SourceCardID) {
							return nil
						}
						return effects.GainControl{
							Target:     item.SourceCardID,
							Controller: winner,
							Duration:   game.IndefiniteDuration(),
							Label:      "Thoughtbound Primoc — the player who controls the most Wizards gains control of it",
						}.Apply(effects.NewContext(g, item))
					})),
		},
	})
}

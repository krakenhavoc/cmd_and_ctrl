package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Convalescent Care — Enchantment {1}{W}{W} (Onslaught, #5610):
//
//	"At the beginning of your upkeep, if you have 5 or less life, you gain 3
//	 life and draw a card."
//
// Convalescence's intervening "if" (CR 603.4): checked as the upkeep begins and
// again as the ability resolves, so a player above 5 life by then gains and
// draws nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "162407d9-3e3c-440f-a7a9-22936d99fc8a",
		Name:         "Convalescent Care",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfPlayers("you have 5 or less life",
				effects.PlayerReads{effects.LifeAtMost(game.FootprintYou)}, effects.OldD040LifeAtMostFive,
				effects.AtYourUpkeep("Convalescent Care — you gain 3 life and draw a card",
					effects.Do(effects.GainLife{Amount: 3}, effects.DrawCards{N: 1}))),
		},
	})
}

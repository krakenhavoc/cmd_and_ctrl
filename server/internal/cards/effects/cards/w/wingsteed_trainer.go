package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wingsteed Trainer — Creature — Human {3}{W}, 2/3 (Jumpstart: Historic
// Horizons 2021 digital, Arena Alchemy; #6479):
//
//	"When Wingsteed Trainer enters the battlefield or attacks, conjure a card
//	 named Stormfront Pegasus into your hand."
//
// One printed ability, one row (WhenThisEntersOrAttacks): the conjured card is
// a new Stormfront Pegasus owned by the Trainer's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "adc18cdb-fe35-4ca3-82c1-a723b17f8c6f",
		Name:         "Wingsteed Trainer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("Wingsteed Trainer — conjure a card named Stormfront Pegasus into your hand",
				effects.Do(effects.CheckConjure("Wingsteed Trainer", effects.Conjure{Names: []string{"Stormfront Pegasus"}, Zone: game.ZoneHand}))),
		},
	})
}

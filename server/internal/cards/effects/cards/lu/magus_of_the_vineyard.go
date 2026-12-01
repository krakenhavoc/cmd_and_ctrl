package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Magus of the Vineyard — Creature — Human Wizard {G}, 1/1 (Commander 2011, S82
// OLD gap batch c018, #5574):
//
//	"At the beginning of each player's first main phase, that player adds
//	 {G}{G}."
//
// Eladamri's Vineyard's trigger over every player's precombat main phase (the
// first main phase): the mana goes to the player whose phase it is, read off
// the event (CR 106.4), and empties at the end of the phase as all mana does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6788809-6b34-4701-89af-b422ba35efb2",
		Name:         "Magus of the Vineyard",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginPrecombatMain, effects.AnyPlayer,
				"Magus of the Vineyard — that player adds {G}{G}",
				effects.ThatPlayerAddsAtTheirFirstMain("{G}{G}")),
		},
	})
}

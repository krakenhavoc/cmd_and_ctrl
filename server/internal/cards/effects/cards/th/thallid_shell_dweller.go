package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Thallid Shell-Dweller — Creature — Fungus {1}{G}, 0/5 (Time Spiral, #5596):
//
//	"Defender
//	 At the beginning of your upkeep, put a spore counter on this creature.
//	 Remove three spore counters from this creature: Create a 1/1 green
//	 Saproling creature token."
//
// The Thallid shape (S82OldB853SporeUpkeep and S82OldB853SaprolingRow) with
// defender printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "481e3a30-fbe9-4ed3-a982-8a73f0dca33b",
		Name:            "Thallid Shell-Dweller",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Triggered:       []game.TriggeredAbility{effects.S82OldB853SporeUpkeep("Thallid Shell-Dweller")},
		Activated:       []effects.ActivatedAbility{effects.S82OldB853SaprolingRow()},
	})
}

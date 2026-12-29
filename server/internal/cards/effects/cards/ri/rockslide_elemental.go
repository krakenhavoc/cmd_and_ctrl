package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rockslide Elemental — {2}{R} Creature — Elemental 1/1 (Alara, #5588):
//
//	"First strike
//	 Whenever another creature dies, you may put a +1/+1 counter on this
//	 creature."
//
// Scavenger Drake's trigger (any creature's death, including an
// opponent's, but not this one's), optional, on the shared body.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c848a9d8-40d5-498d-9da9-e71a9ddeb5ab",
		Name:            "Rockslide Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Triggered:       []game.TriggeredAbility{effects.WatchingCreaturesLeave(effects.OldB514AnotherCreatureDiedMayCounter("Rockslide Elemental"))},
	})
}

package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hungry Hungry Heifer — Creature — Cow {2}{G}, 3/3 (Unglued, gap7 f047,
// #6479):
//
//	"At the beginning of your upkeep, you may remove a counter from a
//	 permanent you control. If you don't, sacrifice this creature."
//
// Chisei's sacrifice-unless-you-remove-a-counter, shared as
// RemoveACounterOrSacrificeThis: a player who declines, or who controls no
// counter to remove, sacrifices it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7ccaf9cc-84c3-4617-ae8a-236c5fe5d2dc",
		Name:         "Hungry Hungry Heifer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Hungry Hungry Heifer — you may remove a counter from a permanent you control; if you don't, sacrifice it", hungryHungryHeiferUpkeep),
		},
	})
}

// hungryHungryHeiferUpkeep: on-disk keys, never renamed, never reused.
var hungryHungryHeiferUpkeep = effects.RemoveACounterOrSacrificeThis("Hungry Hungry Heifer",
	"choose-cards/hungry-hungry-heifer-remove-counter", "option-pick/hungry-hungry-heifer-counter-kind")

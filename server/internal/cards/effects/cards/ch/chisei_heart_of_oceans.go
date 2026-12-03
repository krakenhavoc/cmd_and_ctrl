package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chisei, Heart of Oceans — Legendary Creature — Spirit {2}{U}{U}, 4/4
// (Betrayers of Kamigawa, #5602):
//
//	"Flying
//	 At the beginning of your upkeep, sacrifice Chisei unless you remove a
//	 counter from a permanent you control."
//
// A pay-unless made as Quickling's sacrifice-unless-return: as the trigger
// resolves, a choose_cards prompt names one permanent you control that holds a
// counter, or none, and naming none (or controlling no counter at all, with
// nothing to pay with, CR 118.3) sacrifices Chisei. The counter is of any kind:
// with one kind on the permanent it comes off at once, and with several a
// second prompt names the kind. Chisei herself and the counters on her may be
// the ones chosen. A Chisei that has left, or come back as a new object (CR
// 400.7), is not sacrificed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f91407fe-3c3b-4ffc-81de-cb8c5b0fe526",
		Name:            "Chisei, Heart of Oceans",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Chisei, Heart of Oceans — sacrifice it unless you remove a counter from a permanent you control", chiseiUpkeep),
		},
	})
}

// chiseiUpkeep is effects.RemoveACounterOrSacrificeThis under Chisei's own
// on-disk keys (it is shared with Hungry Hungry Heifer, #6479).
var chiseiUpkeep = effects.RemoveACounterOrSacrificeThis("Chisei, Heart of Oceans",
	"choose-cards/s82-old-b599-chisei-remove-counter", "option-pick/s82-old-b599-chisei-counter-kind")

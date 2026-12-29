package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Purestrain Genestealer — Creature — Tyranid {2}{G}, 1/1:
//
//	"This creature enters with two +1/+1 counters on it.
//	 Vanguard Species — Whenever this creature attacks, you may remove a
//	 +1/+1 counter from it. If you do, search your library for a basic land
//	 card, put it onto the battlefield tapped, then shuffle."
//
// The counter is removed on the yes answer, as the cost of "if you do"; a
// Genestealer that has lost its counters, or left the battlefield, is not
// offered the choice and does nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3d4c7f1a-deca-4bae-90c7-68d623da400e",
		Name:         "Purestrain Genestealer",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters("+1/+1", 2, "Purestrain Genestealer: enters with two +1/+1 counters"),
		},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.WheneverThisAttacks("Purestrain Genestealer — you may remove a +1/+1 counter from it; if you do, search for a basic land",
				// #10099: a declared step, so the trigger-order check can
				// read it.
				effects.Do(effects.MayRemoveAPlusOneCounterToSearchBasicLand{})),
				game.Purpose{Lands: 1}),
		},
	})
}

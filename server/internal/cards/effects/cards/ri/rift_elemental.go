package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rift Elemental — Creature — Elemental {R}, 1/1 (Time Spiral, #5594):
//
//	"{1}{R}, Remove a time counter from a permanent you control or
//	 suspended card you own: This creature gets +2/+0 until end of turn."
//
// The counter cost names a permanent you control with a time counter on it
// or a suspended card you own (a card in exile with suspend and a time
// counter, CR 702.62b): CounterRemovalCost.OrSuspendedCardYouOwn. Chosen,
// not targeted. Removing the last time counter from a suspended card this
// way is suspend's "when the last time counter is removed" (CR 702.62a),
// as Clockspinning's is.
//
// No simplification.
func init() {
	cost := effects.RemoveCountersFrom(game.CounterTime, 1, "a permanent you control or suspended card you own")
	cost.RemoveCounters.OrSuspendedCardYouOwn = true
	effects.Register(effects.Spec{
		OracleID:     "e9602731-2e8e-44ea-96a1-6b38e1efbbd9",
		Name:         "Rift Elemental",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}, Remove a time counter from a permanent you control or suspended card you own: This creature gets +2/+0 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 2}},
			Cost:    effects.Plus(effects.ManaCost("{1}{R}"), cost),
			Effect:  effects.ThisGetsUntilEndOfTurn(2, 0, "Rift Elemental — +2/+0"),
		}},
	})
}

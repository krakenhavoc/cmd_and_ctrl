package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cathars' Crusade — Enchantment {3}{W}{W} (EDHREC rank 553):
//
//	"Whenever a creature you control enters, put a +1/+1 counter on
//	 each creature you control."
//
// The token deck's exponential anthem: N creatures entering is N
// triggers, each growing the whole board. Every entering creature —
// token or card, cast or reanimated — fires it, and the set of
// creatures receiving counters is read when each trigger RESOLVES,
// so the creature that caused the trigger gets its own counter, as
// printed. Counters go through AddCounter, so Doubling Season and
// Hardened Scales apply to each one.
//
// The row is a Do of CounterOnEachCreatureYouControl (#8341), which
// declares its footprint, so tokens entering beside Soul Warden or
// Impact Tremors don't ask for a trigger order.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cc65ac73-5bef-4ecb-ad8e-39199084c027",
		Name:         "Cathars' Crusade",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.CreatureEnteredUnderYourControl, "Cathars' Crusade — a +1/+1 counter on each creature you control", effects.Do(effects.CounterOnEachCreatureYouControl{N: 1})),
		},
	})
}

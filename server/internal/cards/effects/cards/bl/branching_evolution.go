package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Branching Evolution — "If one or more +1/+1 counters would be
// put on a creature you control, twice that many +1/+1 counters
// are put on it instead."
//
// Same predicate shape as Hardened Scales (+1/+1 only, creatures
// only, own permanents, and gated to ev.CounterDelta > 0 — "would be
// PUT ON" is not a removal, CR 122.6 / CR 614.1, #1291) but
// multiplies rather than adds. Architecturally a narrower Doubling
// Season.
//
// All three of Doubling Season / Hardened Scales / Branching
// Evolution on the battlefield together → three-way CR 616 prompt.
// Order: [HS, BE, DS] for 1 counter → (1+1)*2*2 = 8;
// [DS, BE, HS] → (1*2)*2+1 = 5. The test scenarios don't cover
// every permutation, but the engine's apply-loop + prompt shape
// handle N replacements uniformly.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "28fe909b-06e0-424c-9f75-c824a25f5865",
		Name:         "Branching Evolution",
		Completeness: effects.CompletenessFull,
		// #6595: what the replacement does, for the bot.
		Purpose: game.Purpose{DoublesPlusOneCounters: true},
		Replacements: []game.ReplacementEffect{
			{
				Watches:   []game.EventKind{game.EventCounterPlaced},
				AppliesTo: effects.PlusOneCounterPlacementOnYourCreature,
				Commutes:  game.CommuteCounterMultiply,
				Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
					ev.CounterDelta *= 2
					return nil
				},
				Controller: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) uuid.UUID {
					return src.Controller
				},
				Label: "Branching Evolution: double +1/+1 counters",
			},
		},
	})
}

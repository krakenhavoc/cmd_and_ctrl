package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kurgadon — Creature — Beast {4}{G}, 3/3 (Scourge, S82 older-set gap d028,
// #5608):
//
//	"Whenever you cast a creature spell with mana value 6 or greater, put three
//	 +1/+1 counters on this creature."
//
// A cast trigger on your creature spells with mana value 6 or greater (as the
// spell sits on the stack), putting the counters on the Kurgadon as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6ce6aed2-b959-4572-96fd-fee340d5a5ee",
		Name:         "Kurgadon",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.And(effects.Creature(), effects.ManaValueGE(6)),
				"Kurgadon — put three +1/+1 counters on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 3})),
		},
	})
}

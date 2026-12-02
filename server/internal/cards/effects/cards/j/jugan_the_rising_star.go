package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jugan, the Rising Star — Legendary Creature — Dragon Spirit {3}{G}{G}{G},
// 5/5 (Champions of Kamigawa, #5603):
//
//	"Flying
//	 When Jugan dies, you may distribute five +1/+1 counters among any number
//	 of target creatures."
//
// Verdurous Gearhulk's division, on an optional dies trigger and over any
// creatures (opponents' included): the targets and the split are chosen as the
// trigger goes on the stack (CR 603.3d, 601.2d), each target getting at least
// one, and "you may" is asked as it resolves. Each target still legal then
// gets its share (CR 608.2b); with no target nothing happens.
//
// No simplification.
func init() {
	const key = "Jugan, the Rising Star — you may distribute five +1/+1 counters among any number of target creatures"
	effects.Register(effects.Spec{
		OracleID:        "6d138115-36bf-4cf8-8033-197cea2d0208",
		Name:            "Jugan, the Rising Star",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Optional(game.TriggeredAbility{
				Watches:   []game.EventKind{game.EventLTB},
				AppliesTo: effects.ThisDied,
				Targets:   effects.TargetCreature("any number of target creatures").WithCount(0, 0).Dividing(effects.Divide(5)),
				Key:       key,
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.PutDividedCounters(effects.NewContext(g, item), game.CounterPlusOne)
				},
			}, "Jugan, the Rising Star — distribute five +1/+1 counters?"),
		},
	})
}

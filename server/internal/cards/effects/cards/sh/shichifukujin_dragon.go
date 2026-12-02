package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shichifukujin Dragon — Summon Dragon {6}{R}{R}{R}, 0/0 (Celebration cards,
// S82 gap batch e003, #6479):
//
//	"When Shichifukujin Dragon comes into play, put seven +1/+1 counters on it.
//	 {R}{R}{R}, Sacrifice two +1/+1 counters: Put three +1/+1 counters on
//	 Shichifukujin Dragon at end of turn. Play this ability as a sorcery."
//
// The old "comes into play" is an enters trigger (a real stack object, as
// printed, so the 0/0 Dragon waits there with its state-based death pending
// is NOT the case: the trigger is put on the stack as it enters and the
// counters arrive as it resolves). "Sacrifice two +1/+1 counters" is the
// removal cost of two +1/+1 counters from itself; "at end of turn" is the
// next end step, a delayed trigger whose registered body adds three counters
// to the Dragon if it is still there. The ability is sorcery speed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2cb8ba8e-58a5-4a2b-85c1-4abb388c3293",
		Name:         "Shichifukujin Dragon",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Shichifukujin Dragon — put seven +1/+1 counters on it", func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: 7}.Apply(effects.NewContext(g, item))
			}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{R}{R}{R}, Sacrifice two +1/+1 counters: Put three +1/+1 counters on Shichifukujin Dragon at end of turn. Play this ability as a sorcery.",
			Purpose:      game.Purpose{Answers: game.AnswerPump},
			SorcerySpeed: true,
			Cost: game.AbilityCost{
				Mana:           "{R}{R}{R}",
				RemoveCounters: &game.CounterRemovalCost{Counter: game.CounterPlusOne, N: 2},
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.ScheduleDelayedTrigger{
					At:    game.StepEnd,
					Label: "Shichifukujin Dragon — put three +1/+1 counters on it",
					Cards: []uuid.UUID{item.SourceCardID},
					Body:  effects.ShichifukujinThreeCountersBody,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

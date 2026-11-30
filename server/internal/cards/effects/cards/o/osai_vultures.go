package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Osai Vultures — Creature — Bird {1}{W}, 1/1 (Legends, S82 OLD batch 873, #5639):
//
//	"Flying
//	 At the beginning of each end step, if a creature died this turn, put a
//	 carrion counter on this creature.
//	 Remove two carrion counters from this creature: This creature gets +1/+1
//	 until end of turn."
//
// An intervening "if" (CR 603.4) on the table-wide creatures-died tally,
// checked as each end step begins and again on resolution. The pump's cost is
// the two counters, paid on announcement.
func init() {
	const kind = "carrion"
	died := func(g *game.Game) bool { return effects.B11CreaturesDiedThisTurn(g) > 0 }
	trig := effects.AtEachStep(game.StepEnd, "Osai Vultures — put a carrion counter on it",
		effects.Do(effects.CounterOnThis{Kind: kind, N: 1}))
	when := trig.AppliesTo
	trig.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return died(g) && (when == nil || when(ev, source, lki, g))
	}
	effects.Register(effects.Spec{
		OracleID:        "65b7a7ca-0e39-4612-9bcd-743bf903544a",
		Name:            "Osai Vultures",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{Name: "a creature died this turn", Test: func(ctx *effects.Context) bool { return died(ctx.Game) }}, trig),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove two carrion counters from this creature: This creature gets +1/+1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.RemoveCountersFromThis(kind, 2),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				return effects.BoostUntilEOT{Target: item.SourceCardID, Power: 1, Toughness: 1, Label: "Osai Vultures — +1/+1"}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

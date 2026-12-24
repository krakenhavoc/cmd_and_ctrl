package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Orochi Hatchery — Artifact {X}{X} (Commander 2015, S82 gap batch c012,
// #5546):
//
//	"This artifact enters with X charge counters on it.
//	 {5}, {T}: Create a 1/1 green Snake creature token for each charge counter
//	 on this artifact."
//
// The X counters are the printed CR 614.1c entry clause (Hangarback Walker's
// XCounters, seeded on the entry event as it enters). The ability counts the
// charge counters as it resolves (CR 608.2h), as the Hatchery last existed if
// it has left.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "65fb1945-ed7a-4f1b-bc6b-166cbec1d8ec",
		Name:                       "Orochi Hatchery",
		Completeness:               effects.CompletenessFull,
		XMatters:                   true,
		EntersWithCountersFromCast: []game.EntryCountersFromCast{effects.XCounters(game.CounterCharge)},
		Activated: []effects.ActivatedAbility{{
			Label: "{5}, {T}: Create a 1/1 green Snake creature token for each charge counter on this artifact.",
			// #8006: a 1/1 Snake per charge counter, the only kind it
			// holds, priced by its count (Twitching Doll's shape).
			Purpose: game.Purpose{TokensCounted: game.TokenCountSourceCounters, CreatureTokenPower: 1, CreatureTokenToughness: 1,
				Answers: game.AnswerMakesBlocker},
			Cost: effects.Plus(effects.ManaCost("{5}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				n := 0
				if info, ok := ctx.SourcePermanent(); ok {
					n = info.Counters[game.CounterCharge]
				}
				if n <= 0 {
					return nil
				}
				return effects.CreateToken{Template: effects.TokenCard("1/1 green Snake"), N: n}.Apply(ctx)
			},
		}},
	})
}

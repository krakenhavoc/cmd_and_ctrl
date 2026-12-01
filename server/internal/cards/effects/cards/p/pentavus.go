package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pentavus — Artifact Creature — Construct {7}, 0/0 (Commander 2014, S82 gap
// batch c013, #5553):
//
//	"This creature enters with five +1/+1 counters on it.
//	 {1}, Remove a +1/+1 counter from this creature: Create a 1/1 colorless
//	 Pentavite artifact creature token with flying.
//	 {1}, Sacrifice a Pentavite: Put a +1/+1 counter on this creature."
//
// The entry counters are a self-replacement (CR 614.1c); the counter is a cost
// (Monoskelion's), so a response cannot spend it twice; the sacrifice is a cost
// of one Pentavite (any, whoever made it) and the counter goes on Pentavus as
// the ability resolves, if it is still on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1c0d4f28-2494-45b0-acb8-921fee602c01",
		Name:         "Pentavus",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldB031SelfEntersWithCounters(game.CounterPlusOne, 5)},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}, Remove a +1/+1 counter from this creature: Create a 1/1 colorless Pentavite artifact creature token with flying.",
				Purpose: game.Purpose{Answers: game.AnswerValue, Tokens: 1, CreatureTokens: 1},
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.RemoveCountersFromThis(game.CounterPlusOne, 1)),
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Pentavite artifact with flying"), N: 1}),
			},
			{
				Label:   "{1}, Sacrifice a Pentavite: Put a +1/+1 counter on this creature.",
				Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeN(1, "a Pentavite", effects.HasSubtype("Pentavite"))),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.B14PutCounters(ctx, ctx.Source(), map[string]int{game.CounterPlusOne: 1})
				},
			},
		},
	})
}

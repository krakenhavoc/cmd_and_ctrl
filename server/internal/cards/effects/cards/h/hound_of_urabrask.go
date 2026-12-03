package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hound of Urabrask — Creature — Phyrexian {3}{R}{R}, 3/3 (Unknown Event, S82 gap7
// batch f059, #6479):
//
//	"Oildying (When this creature dies, if it had no oil counters on it, return it
//	 to the battlefield under its owner's control with an oil counter on it.)
//	 Hound of Urabrask gets +1/+1 for each oil counter on it.
//	 As long as Hound of Urabrask has an oil counter on it, it has double strike."
//
// Oildying is undying over oil counters (game.KeywordOildying, the same dies
// trigger read off the last-known abilities, with the counter on the entry event).
// The pump is a layer 7c count of the oil counters on the source; the double strike
// is a layer 6 grant while it has at least one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "31bfb6ca-4455-4e3d-8f0f-e82f71990d61",
		Name:            "Hound of Urabrask",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordOildying},
		Static: []game.StaticAbility{
			{
				Label:     "Hound of Urabrask gets +1/+1 for each oil counter on it.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: effects.SelfCreature,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					n := source.Counters[effects.S82OneOilCounter]
					c.Power += n
					c.Toughness += n
				},
			},
			effects.KeywordGrant(func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.SelfCreature(target, g, source) && source.Counters[effects.S82OneOilCounter] > 0
			}, "double strike"),
		},
	})
}

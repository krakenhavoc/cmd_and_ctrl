package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Triskelavus — Artifact Creature — Construct {7}, 1/1 (Commander 2011, S82 OLD
// gap batch c019, #5574):
//
//	"Flying
//	 This creature enters with three +1/+1 counters on it.
//	 {1}, Remove a +1/+1 counter from this creature: Create a 1/1 colorless
//	 Triskelavite artifact creature token with flying. It has "Sacrifice this
//	 token: This token deals 1 damage to any target.""
//
// Triskelion's entry counters (CR 614.1c) and counter-removal cost, with the
// ability making a token instead of pinging. The Triskelavite is the printed
// token with the sacrifice ability the Triskelavus gives it, filed as a
// catalog token template (PrintedC019Triskelavite), so the ability is on every
// token it makes and survives a restore. Removing the counter is a cost, so
// the token is made even if the Triskelavus has since left.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e958f7bf-3011-4175-b467-ca225a9b7ad2",
		Name:            "Triskelavus",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters(game.CounterPlusOne, 3, "Triskelavus: enters with three +1/+1 counters"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Remove a +1/+1 counter from this creature: Create a 1/1 colorless Triskelavite artifact creature token with flying. It has \"Sacrifice this token: This token deals 1 damage to any target.\"",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.RemoveCountersFromThis(game.CounterPlusOne, 1)),
			Effect:  effects.Do(effects.CreateToken{Template: effects.C019TriskelaviteToken(), N: 1}),
		}},
	})
}

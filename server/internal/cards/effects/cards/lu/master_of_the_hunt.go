package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Master of the Hunt — Creature — Human {2}{G}{G}, 2/2 (Legends, S82 OLD
// b866, #5639):
//
//	"{2}{G}{G}: Create a 1/1 green Wolf creature token named Wolves of the
//	 Hunt. It has "bands with other creatures named Wolves of the Hunt.""
//
// The token carries the "bands with other creatures named Wolves of the
// Hunt" ability (game.BandsWithOtherNamed, CR 702.22b-c), so Wolves of the
// Hunt band with each other and divide a shared opponent's combat damage as
// the rules text says. A {2}{G}{G} cost with no {T}, so it can be activated
// the turn the Master arrives and any number of times.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cdf89ad2-ce08-4708-88c2-8acdc861526d",
		Name:         "Master of the Hunt",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{G}{G}: Create a 1/1 green Wolf creature token named Wolves of the Hunt. It has \"bands with other creatures named Wolves of the Hunt.\"",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
			Cost:    effects.ManaCost("{2}{G}{G}"),
			Effect: effects.Do(effects.CreateToken{
				Template: effects.TokenCard("1/1 green Wolf named Wolves of the Hunt with bands with other creatures named Wolves of the Hunt"),
				N:        1,
			}),
		}},
	})
}

package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Orcish Librarian — Creature — Orc {1}{R}, 1/1 (Ice Age, #5636):
//
//	"{R}, {T}: Look at the top eight cards of your library. Exile four of
//	 them at random, then put the rest on top of your library in any order."
//
// The controller looks at the top eight (CR 701.20: a look, not a
// reveal), four of them are chosen at random from the persisted pick
// stream (#744) and exiled as one move, and once that has settled the
// controller orders the rest on top through the look-at prompt
// (S82SeamSubsetLookExileAtRandom). A library shorter than eight shows
// what it has; with four or fewer cards, all of them are exiled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3a05904d-5439-446d-a2a1-1475c9c7371d",
		Name:         "Orcish Librarian",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}, {T}: Look at the top eight cards of your library. Exile four of them at random, then put the rest on top of your library in any order.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{R}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.S82SeamSubsetLookExileAtRandom{N: 8, Exile: 4}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

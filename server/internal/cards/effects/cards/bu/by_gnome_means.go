package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// By Gnome Means — Enchantment {2}{W} (Unfinity, S82 gap8 g024, seam S8-12,
// #6479):
//
//	"{1}{W}, Remove a counter from a permanent you control: Create a 1/1
//	 colorless Gnome artifact creature token.
//	 {1}{W}, Sacrifice an artifact: Choose any kind of counter a printed card
//	 refers to, then put one of that counter on target permanent."
//
// The first cost is O'aka's "remove a counter from a permanent you control"
// (any kind, named with the permanent at announce, CR 602.2b). The kinds of
// counter printed cards refer to are the card database's list
// (OracleFactsSource.PrintedCounterKinds, S8-12: every kind any card's
// oracle text names); the choice is made as the ability resolves, and the
// counter goes on the target if it is still legal (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bc827191-e7ed-45ae-a084-a19d16b936e3",
		Name:         "By Gnome Means",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}{W}, Remove a counter from a permanent you control: Create a 1/1 colorless Gnome artifact creature token.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{1}{W}"), effects.RemoveCountersFrom("", 1, "a permanent you control")),
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Gnome artifact"), N: 1}),
			},
			{
				Label:   "{1}{W}, Sacrifice an artifact: Choose any kind of counter a printed card refers to, then put one of that counter on target permanent.",
				Purpose: game.Purpose{Answers: game.AnswerPump},
				Cost:    effects.Plus(effects.ManaCost("{1}{W}"), effects.B10SacrificeAnArtifact()),
				Targets: effects.TargetPermanent("target permanent"),
				Effect:  effects.ChooseAPrintedCounterKindForTheTarget("By Gnome Means", effects.ByGnomeMeansKindPicked),
			},
		},
	})
}

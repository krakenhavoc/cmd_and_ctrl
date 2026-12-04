package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Remodel — Instant {2}{G} (Unhinged, #6479 f163):
//
//	"If you control two or more green permanents that share an artist, you may
//	 cast this spell without paying its mana cost.
//	 Exile target artifact."
//
// The free cast is an alternative cost (CR 118.9) with a condition judged as
// the spell is cast and in the view. Two permanents share an artist when their
// printings credit the same illustrator (game.PrintedFacts, S7-10), compared
// without regard to case; green is read through the layers, and a token or a
// copy with no printing credits nobody.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "458288d2-c3b5-48de-9845-dfc1894ee82e",
		Name:         "Remodel",
		Completeness: effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{{
			Key:       "free",
			Label:     "Cast without paying its mana cost (you control two or more green permanents that share an artist)",
			ManaCost:  "",
			Condition: effects.YouControlTwoPermanentsSharingAnArtist("G"),
		}},
		Purpose: game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.ExileFirstTarget(ctx.Game, item)
		},
	})
}

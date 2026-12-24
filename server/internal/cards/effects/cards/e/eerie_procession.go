package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Eerie Procession — Sorcery — Arcane {2}{U} (Champions of Kamigawa, S82
// #5603):
//
//	"Search your library for an Arcane card, reveal that card, put it into
//	 your hand, then shuffle."
//
// A plain tutor to hand over a type-line word ("Arcane" is a word of the
// spell's text, CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "58dde1b0-bb01-4f72-9408-21c0404c1cfd",
		Name:         "Eerie Procession",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			arcane := ctx.TextSubtype("Arcane")
			return effects.SearchLibrary{
				Player:    ctx.Controller(),
				Predicate: func(c game.Card) bool { return c.HasSubtypeWord(arcane) },
				Dest:      game.ZoneHand,
				Limit:     1,
				Reveal:    true,
				Shuffle:   true,
				Reason:    "Eerie Procession — an Arcane card",
			}.Apply(ctx)
		},
	})
}

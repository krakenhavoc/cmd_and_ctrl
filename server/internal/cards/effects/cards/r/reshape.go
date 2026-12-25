package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reshape — Sorcery {X}{U}{U} (Darksteel, S82 OLD gap batch d067, #5605):
//
//	"As an additional cost to cast this spell, sacrifice an artifact.
//	 Search your library for an artifact card with mana value X or less, put it
//	 onto the battlefield, then shuffle."
//
// Splitting the Powerstone's sacrifice as an additional cost, and Whir of
// Invention's search with X read as the spell resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "42a3855d-25ab-45b3-9e5d-9a0f3da35a05",
		Name:           "Reshape",
		Completeness:   effects.CompletenessFull,
		XMatters:       true,
		Purpose:        game.Purpose{SearchesLibrary: true, SearchesForX: true, Tutors: 1, Answers: game.AnswerValue},
		AdditionalCost: effects.SacrificeCost("an artifact", effects.Artifact()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			return effects.SearchLibrary{
				Player:    ctx.Controller(),
				Predicate: func(c game.Card) bool { return c.IsArtifact() && c.ManaValue() <= x },
				Dest:      game.ZoneBattlefield,
				Limit:     1,
				Shuffle:   true,
				Reason:    "Reshape — artifact card with mana value X or less",
				Source:    item.SourceCardID,
			}.Apply(ctx)
		},
	})
}

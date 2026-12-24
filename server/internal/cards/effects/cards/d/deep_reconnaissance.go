package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deep Reconnaissance — Sorcery {2}{G} (Odyssey, S82 gap batch d012, #5613):
//
//	"Search your library for a basic land card, put that card onto the battlefield
//	 tapped, then shuffle.
//	 Flashback {4}{G}"
//
// The search is a library search for any basic land (or none), with the shuffle
// after it; a flashback cast is exiled afterwards (CR 702.34a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "a823e880-3d5f-4186-a7da-e710a7db583c",
		Name:             "Deep Reconnaissance",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{SearchesLibrary: true, Lands: 1, Answers: game.AnswerValue},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{4}{G}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.SearchLibrary{
				Player:        item.Controller,
				Predicate:     effects.IsBasicLand,
				Dest:          game.ZoneBattlefield,
				Limit:         1,
				Shuffle:       true,
				TappedOnEntry: true,
				Reason:        "Deep Reconnaissance — a basic land",
			}.Apply(ctx)
		},
	})
}

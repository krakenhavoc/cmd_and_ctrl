package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Yavimaya Dryad — Creature — Dryad {1}{G}{G} 2/1 (Commander 2020, S82 older-set gap c007, #5513):
//
//	"Forestwalk
//	 When this creature enters, you may search your library for a Forest card, put
//	 it onto the battlefield tapped under target player's control, then shuffle."
//
// Rootweaver Druid's "enters under another player's control" search
// (SearchLibrarySpec.FirstEntersUnderControlOf): you search your own library, the
// Forest comes in tapped under the target player's control (yours too, if you
// target yourself), and you shuffle only if you searched. "Forest" is a word of
// the Dryad's text, so a land type changed by an effect is read as it now says.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6d1a1ea3-6d83-4bee-a7fe-0ddd0f3019cf",
		Name:            "Yavimaya Dryad",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"forestwalk"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Yavimaya Dryad — you may search your library for a Forest card and put it onto the battlefield tapped under target player's control",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						var who uuid.UUID
						for _, t := range ctx.LegalTargets() {
							if t.Kind == game.TargetPlayer {
								who = t.ID
							}
						}
						if who == uuid.Nil {
							return nil
						}
						forest := ctx.TextSubtype("Forest")
						return effects.SearchLibrary{
							Player:        item.Controller,
							Predicate:     func(c game.Card) bool { return c.HasSubtype(forest) },
							Dest:          game.ZoneBattlefield,
							Limit:         1,
							Optional:      true,
							Shuffle:       true,
							TappedOnEntry: true,
							Reason:        "Yavimaya Dryad — a Forest card, tapped, under the target player's control",
							FirstEnters:   who,
						}.Apply(ctx)
					}),
				effects.TargetPlayer("target player")),
		},
	})
}

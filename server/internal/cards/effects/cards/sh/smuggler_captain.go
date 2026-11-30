package cardssh

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Smuggler Captain — Creature — Human Pirate {3}{B}, 2/2 (Conspiracy: Take
// the Crown, #5540):
//
//	"Draft this card face up.
//	 As you draft a card, you may reveal it, note its name, then turn
//	 this card face down.
//	 When this creature enters, you may search your library for a card
//	 with a name you noted for cards named Smuggler Captain, reveal it,
//	 put it into your hand, then shuffle."
//
// The draft-time lines are C2's draft's (internal/draft, #6102, CR
// 905.2c), which notes the drafted card's name. The enters trigger is
// Welkin Hawk's optional search with the noted names, read as it
// resolves; you may fail to find (CR 701.23b). Outside a draft no name
// was noted, so the search finds nothing and only shuffles (#5724's
// blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc90b4aa-ba5e-4188-939d-b3920bd9ab0d",
		Name:         "Smuggler Captain",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WhenThisEnters("Smuggler Captain — search your library for a card with a noted name",
				func(g *game.Game, item *game.StackItem) error {
					names := effects.DraftNotedNamesFor(g, item.Controller, "Smuggler Captain")
					return effects.SearchLibrary{
						Player: item.Controller,
						Predicate: func(c game.Card) bool {
							return slices.ContainsFunc(names, func(n string) bool { return game.HasName(c, n) })
						},
						Dest:    game.ZoneHand,
						Limit:   1,
						Reveal:  true,
						Shuffle: true,
						Reason:  "Smuggler Captain — a card with a name you noted",
					}.Apply(effects.NewContext(g, item))
				}),
				"Search your library for a card with a name you noted for Smuggler Captain?"),
		},
	})
}

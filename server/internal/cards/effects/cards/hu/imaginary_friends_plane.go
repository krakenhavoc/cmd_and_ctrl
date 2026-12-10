package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Imaginary Friends (Plane) — Plane — Secret Lair (Secret Lair plane, the
// owner's Q1 a; GAP9 batch h020, seam S9-11, #6479):
//
//	"Players may cast spells as though they were other cards legal in this
//	 game's format with the same type and mana cost. (Mana cost includes
//	 color.)
//	 Whenever chaos ensues, exile cards from the top of your library until
//	 you reveal a nonland card. You may cast that card without paying its
//	 mana cost, but only as another card following this plane's first
//	 ability. Put the rest on the bottom of your library in a random order."
//
// The first ability is a cast-as permission for every player (seam S8-25,
// game/cast_as.go): a nonland card any player could cast may be declared,
// through the closed card-name prompt, as another catalog card (the
// owner's Q2 a) with exactly its card types and an identical mana cost
// (CR 202.1, colour included) that is legal in Commander, C2's format, and
// is then cast as that card. The chaos ability (CR 311.7) exiles from the
// planar controller's library until a nonland card; the other exiled cards
// go to the bottom in a random order, and the nonland card may be cast
// free during the resolution (CR 608.2g) only as another card under the
// first ability: the card name is asked first and the card is that card
// before the free cast is offered (game/cast_as_free.go, seam S9-11). A
// card not cast stays in exile as itself. No simplification.
func init() {
	const name = "Imaginary Friends"
	effects.Register(effects.Spec{
		OracleID:     "ae9aa9e8-a522-4a9a-9acf-0b1c6d48e8e8",
		Name:         "Imaginary Friends (Plane)",
		Completeness: effects.CompletenessFull,
		CastAs: []game.CastAsPermission{{
			Label:     "Cast as another card",
			Text:      "Players may cast spells as though they were other cards legal in this game's format with the same type and mana cost.",
			Who:       game.CastAsEveryPlayer,
			To:        game.CastAsSameManaCost,
			NonLand:   true,
			SameTypes: true,
			LegalIn:   []string{"commander"},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues(name+" — exile until a nonland card; you may cast it free, but only as another card; the rest on the bottom in a random order",
				func(g *game.Game, item *game.StackItem) error {
					return effects.ExileUntilNonlandMayCastFreeAsAnotherCard(effects.NewContext(g, item), 0, name)
				}),
		},
	})
}

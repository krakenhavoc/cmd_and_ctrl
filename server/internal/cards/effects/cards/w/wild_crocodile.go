package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wild Crocodile — Host Creature — Crocodile {1}{G}, 1/1 (Unstable, S82 GAP7 f153, #6479):
//
//	"When this creature enters, search your library for a basic land card,
//	 reveal it, put it into your hand, then shuffle."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability. Finding nothing is allowed (CR 701.23b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "957ba875-b8d4-48e2-bbd7-993694a936f3",
		Name:         "Wild Crocodile",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.WhenThisEnters("Wild Crocodile — search for a basic land card, reveal it, put it into your hand, then shuffle", func(g *game.Game, item *game.StackItem) error {
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: effects.IsBasicLand,
					Dest:      game.ZoneHand,
					Limit:     1,
					Reveal:    true,
					Shuffle:   true,
					Reason:    "Wild Crocodile — a basic land card, to your hand",
				}.Apply(effects.NewContext(g, item))
			})),
		},
	})
}

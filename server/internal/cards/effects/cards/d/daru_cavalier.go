package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Daru Cavalier — Creature — Human Soldier {3}{W}, 2/2 (Onslaught, #5610):
//
//	"First strike
//	 When this creature enters, you may search your library for a card named
//	 Daru Cavalier, reveal it, put it into your hand, then shuffle."
//
// First strike is a printed keyword; the search is Alpine Houndmaster's with one
// name and a shuffle (CR 701.24d): optional, so a controller who declines
// neither searches nor shuffles, and one who searches may fail to find a card
// (CR 701.23b).
//
// No simplification.
func init() {
	const label = "Daru Cavalier — you may search your library for a card named Daru Cavalier"
	effects.Register(effects.Spec{
		OracleID:        "ba0291ad-09ea-4fee-baa9-7778fbbb6ba7",
		Name:            "Daru Cavalier",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Purpose:         game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(label, func(g *game.Game, item *game.StackItem) error {
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: func(c game.Card) bool { return game.HasName(c, "Daru Cavalier") },
					Dest:      game.ZoneHand,
					Limit:     1,
					Optional:  true,
					Reveal:    true,
					Shuffle:   true,
					Reason:    "Daru Cavalier — a card named Daru Cavalier",
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

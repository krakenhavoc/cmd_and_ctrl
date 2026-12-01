package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Screaming Seahawk — Creature — Bird {4}{U}, 2/2 (Conspiracy, S82 gap batch
// c015, #5557):
//
//	"Flying
//	 When this creature enters, you may search your library for a card named
//	 Screaming Seahawk, reveal it, put it into your hand, then shuffle."
//
// Flying rides PrintedKeywords. Wretched Throng's search: "you may" is
// SearchLibrary's Optional, so the controller can decline the search and the
// shuffle.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "02b5ea0b-c0a3-4213-9064-e688190fca5e",
		Name:            "Screaming Seahawk",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Screaming Seahawk — search your library for a card named Screaming Seahawk",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:    item.Controller,
						Predicate: func(c game.Card) bool { return c.Name == "Screaming Seahawk" },
						Dest:      game.ZoneHand,
						Limit:     1,
						Reveal:    true,
						Shuffle:   true,
						Optional:  true,
						Reason:    "Screaming Seahawk — you may search for a card named Screaming Seahawk",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

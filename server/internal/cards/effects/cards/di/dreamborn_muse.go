package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dreamborn Muse — Creature — Spirit {2}{U}{U}, 2/2 (Commander 2011, S82 OLD gap
// batch c018, #5574):
//
//	"At the beginning of each player's upkeep, that player mills X cards, where
//	 X is the number of cards in their hand."
//
// Worry Beads's trigger over every upkeep, anyone's: the player whose upkeep it
// is, read off the event, mills as many cards as are in their hand as the
// trigger resolves. A library with fewer cards mills what it has and nobody
// loses for it (CR 701.17b); an empty hand mills nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "68d7f338-c6e7-4372-b41c-901e39e08bde",
		Name:         "Dreamborn Muse",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtEachUpkeep("Dreamborn Muse — that player mills X cards, where X is the number of cards in their hand",
				effects.EachUpkeepThatPlayerMillsTheirHandSize),
		},
	})
}

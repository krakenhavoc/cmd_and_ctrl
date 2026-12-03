package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Klement, Nature Acolyte — Legendary Creature — Tiefling Cleric {1}{G}{W}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f087, #6479):
//
//	"When Klement, Nature Acolyte leaves the battlefield, create a 4/4 green Ox
//	 creature token."
//
// A leaves-the-battlefield trigger (WhenThisLeaves), whatever zone it goes to,
// that makes the table's 4/4 green Ox for its last controller (CR 603.10a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dd1960ae-7e67-42aa-a2eb-59205126aa11",
		Name:         "Klement, Nature Acolyte",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisLeaves("Klement, Nature Acolyte — create a 4/4 green Ox creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("4/4 green Ox"), N: 1})),
		},
	})
}

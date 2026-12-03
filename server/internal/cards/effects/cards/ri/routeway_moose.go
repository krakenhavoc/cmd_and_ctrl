package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Routeway Moose — Creature — Elk Mount {1}{G}, 3/3 (Alchemy: Aetherdrift,
// S82 GAP7 batch f106, #6479):
//
//	"Whenever this creature attacks while saddled, seek a land card and put
//	 it onto the battlefield tapped.
//	 Saddle 2"
//
// Saddle is the keyword (CR 702.171). The trigger reads "saddled" as the
// attack is declared; the seek (seek.go, seam S7-03) puts one random land
// card of the library onto the battlefield tapped, without searching or
// shuffling.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "de19cc3f-e93c-4fde-94e6-398565e1d747",
		Name:         "Routeway Moose",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1},
		Activated:    []effects.ActivatedAbility{effects.Saddle(2)},
		Triggered: []game.TriggeredAbility{
			effects.AttacksWhileSaddled("Routeway Moose — seek a land card and put it onto the battlefield tapped",
				effects.Do(effects.Seek{N: 1, Dest: game.ZoneBattlefield, Tapped: true, Match: func(c game.Card) bool { return c.IsLand() }})),
		},
	})
}

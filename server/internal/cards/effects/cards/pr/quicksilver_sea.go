package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Quicksilver Sea — Plane — Mirrodin (Planechase Anthology; S8-27, #6479):
//
//	"When you planeswalk to Quicksilver Sea and at the beginning of your
//	 upkeep, scry 4.
//	 Whenever chaos ensues, reveal the top card of your library. You may play
//	 it without paying its mana cost."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The chaos
// ability reveals the top card and offers it during the resolution
// (RevealTopMayPlayFree, S8-27): a land as a land play only while the
// player could play one (CR 305.2b, 305.3), any other card as a free cast
// (CR 608.2g). A card not played stays on top of the library.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "53517dbf-7b32-423a-af76-afd39b876a1a",
		Name:         "Quicksilver Sea",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 4},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Quicksilver Sea — scry 4", effects.Do(effects.Scry{N: 4})),
			effects.WheneverChaosEnsues("Quicksilver Sea — reveal the top card of your library; you may play it without paying its mana cost",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RevealTopMayPlayFree(effects.NewContext(g, item), item.Controller, "Quicksilver Sea")
				}),
		},
	})
}

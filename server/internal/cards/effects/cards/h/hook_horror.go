package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hook Horror — Creature — Horror {4}{B}, 3/3 (Alchemy: Baldur's Gate, S82
// GAP7 f113, #6479):
//
//	"Molting Exoskeleton — When Hook Horror dies, it perpetually gets
//	 -1/-1. Then if that card's toughness is 1 or greater, return it to the
//	 battlefield under its owner's control."
//
// The card in the graveyard takes the perpetual -1/-1 (S7-04), and its
// toughness is read from the card as it now is, printed 3 plus every
// perpetual change, so it comes back as a 2/2, then a 1/1, and the third
// death leaves it in the graveyard. A card that is no longer in the
// graveyard (exiled in response) is not that object any more and neither
// shrinks nor returns (CR 400.7).
//
// No simplification.
func init() {
	const label = "Molting Exoskeleton — Hook Horror perpetually gets -1/-1; then if that card's toughness is 1 or greater, return it to the battlefield under its owner's control"
	effects.Register(effects.Spec{
		OracleID:     "ac81863b-10fe-44cb-bcd8-d704f89ff836",
		Name:         "Hook Horror",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies(label, effects.Gap7HookHorrorMolt),
		},
	})
}

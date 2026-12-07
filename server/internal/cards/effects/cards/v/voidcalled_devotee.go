package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Voidcalled Devotee — Creature — Human Soldier {1}{B}{B} 3/3 (Alchemy: Edge
// of Eternities, S82 GAP8 g050, seam S8-30, #6479):
//
//	"Haste
//	 Whenever this creature attacks, conjure a card named Cantor of the
//	 Refrain into your graveyard.
//	 Warp {1}{B}"
//
// The conjured Cantor (cantor_of_the_refrain.go) returns from the graveyard
// the next time its owner casts a spell for its warp cost. Warp is the
// shared alternative cost (CR 702.185a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "95608c78-caa5-46e5-90a9-86fb2e14522b",
		Name:             "Voidcalled Devotee",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"haste"},
		AlternativeCosts: []game.AlternativeCost{effects.Warp("{1}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Voidcalled Devotee — conjure a card named Cantor of the Refrain into your graveyard",
				effects.Do(effects.CheckConjure("Voidcalled Devotee", effects.Conjure{Names: []string{"Cantor of the Refrain"}, Zone: game.ZoneGraveyard}))),
		},
	})
}

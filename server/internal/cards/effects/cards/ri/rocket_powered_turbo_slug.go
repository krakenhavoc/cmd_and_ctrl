package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rocket-Powered Turbo Slug — Creature — Slug {3}{R}, 3/1 (Unhinged, S82
// GAP10 seam S10-08, #6479):
//
//	"Super haste (This may attack the turn before you cast it. (You may put
//	 this card from your hand onto the battlefield tapped and attacking
//	 during your declare attackers step. If you do, you lose the game at the
//	 beginning of your next turn's end step unless you pay this card's mana
//	 cost during that turn.))"
//
// The super haste special action (game/super_haste.go): put from the hand
// tapped and attacking during your declare attackers step, never declared,
// then a delayed "you lose the game" at the beginning of your next turn's
// end step, cancelled by paying {3}{R} during that turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "8b7368a1-ac21-4bf4-a598-8f20c4ca5cb0",
		Name:           "Rocket-Powered Turbo Slug",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.SuperHaste()},
	})
}

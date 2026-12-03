package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lukamina, Hawk Form — Legendary Creature — Bird Druid {2}{G}{W}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f141, #6479), a specialized
// Lukamina, Moon Druid (S7-07):
//
//	"Flying, lifelink
//	 When Lukamina, Hawk Form dies, it unspecializes. If it unspecializes this
//	 way, return it to the battlefield tapped."
func init() {
	effects.Register(effects.Spec{
		OracleID:        "02374eee-d408-4ef5-b057-d2e158e3b0cb",
		Name:            "Lukamina, Hawk Form",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "lifelink"},
		Triggered:       []game.TriggeredAbility{effects.LukaminaDies("Lukamina, Hawk Form")},
	})
}

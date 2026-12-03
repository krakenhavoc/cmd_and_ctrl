package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lukamina, Scorpion Form — Legendary Creature — Scorpion Druid {2}{B}{G}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f141, #6479), a specialized
// Lukamina, Moon Druid (S7-07):
//
//	"Deathtouch
//	 Lukamina, Scorpion Form must be blocked if able.
//	 When Lukamina, Scorpion Form dies, it unspecializes. If it unspecializes
//	 this way, return it to the battlefield tapped."
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c2783db6-33a2-4f8f-a50d-63566bf74d58",
		Name:            "Lukamina, Scorpion Form",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Static:          []game.StaticAbility{effects.MustBeBlocked()},
		Triggered:       []game.TriggeredAbility{effects.LukaminaDies("Lukamina, Scorpion Form")},
	})
}

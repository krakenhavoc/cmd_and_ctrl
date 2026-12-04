package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Overt Operative — Creature — Human Ninja Rigger {3}{B}, 2/3 (Unstable,
// S82 GAP7 f148, #6479):
//
//	"Menace
//	 Whenever this creature deals combat damage to a player, it assembles a
//	 Contraption. (Put the top card of your Contraption deck face up onto
//	 one of your sprockets.)"
//
// The creature is the one assembling, so as a Rigger each Steamflogger
// Boss its controller controls doubles it (Assemble.ByThis).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "391df15f-e346-46aa-8987-56dfb18c1844",
		Name:            "Overt Operative",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Overt Operative — it assembles a Contraption", effects.Do(effects.Assemble{N: 1, ByThis: true})),
		},
	})
}

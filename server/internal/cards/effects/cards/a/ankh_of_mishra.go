package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ankh of Mishra — Artifact {2} (Limited Edition Alpha, S82 OLD b900, #5642):
//
//	"Whenever a land enters, this artifact deals 2 damage to that land's
//	 controller."
//
// Zo-Zu the Punisher's trigger, any land entering under any player's control.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "63c1eda1-3e6f-4e9c-adf3-a43164df98bb",
		Name:         "Ankh of Mishra",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.OldB900LandEntersDamageItsController("Ankh of Mishra", 2)},
	})
}

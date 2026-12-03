package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f012_helpers.go — shared bodies for gap7 batch f012 (#6479, S82).

// YouControlATappedCreature is the condition "you control a tapped creature"
// (Supply Caravan, Pursued by Something), read through the layered view as the
// trigger is checked and again as it resolves (CR 603.4).
func YouControlATappedCreature(g *game.Game, you uuid.UUID) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && c.IsCreature() && c.Tapped {
			return true
		}
	}
	return false
}

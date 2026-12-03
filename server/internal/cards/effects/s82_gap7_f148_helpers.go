package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f148_helpers.go — shared bodies for S82 GAP7 batch f148 (#6479).

// TargetCreatureWithPowerAtMostItsControllersGraveyardCreatures is "target
// creature an opponent controls with power less than or equal to the
// number of creature cards in its controller's graveyard" (Neural
// Network). The target's own controller's graveyard is counted, and the
// power is read through the layers, so the clause is judged again as the
// ability resolves (CR 608.2b).
func TargetCreatureWithPowerAtMostItsControllersGraveyardCreatures() *game.TargetSpec {
	return BattlefieldSpec("creature", "target creature an opponent controls with power less than or equal to the number of creature cards in its controller's graveyard",
		And(Creature(), OpponentControls(), func(g *game.Game, _ uuid.UUID, c game.Card) bool {
			return c.CurrentPower() <= len(GraveyardIDs(g, c.Controller, func(gc game.Card) bool { return gc.IsCreature() }))
		}))
}

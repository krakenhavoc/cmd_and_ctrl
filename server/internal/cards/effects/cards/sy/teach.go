package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// teach.go — teach (game/teach.go), a Mystery Booster 2 playtest keyword
// (Pyromancy 101). A card declares Spec.TeachCost; the engine exiles the
// resolving spell taught to a creature, and the layer pass grants that
// creature the bundle game.TeachGrantKey with the taught card as grantor.
// The one thing filed here is that shared bundle (TeachGrant): "{T}: Copy
// the exiled card. You may cast the copy for its teach cost."
func init() {
	grants := []effects.AbilityGrant{effects.TeachGrant()}
	effects.CheckGrants("teach", grants)
	effects.FileDef(game.GrantKey(game.TeachGrantKey), effects.BuildGrantDef(grants[0]))
}

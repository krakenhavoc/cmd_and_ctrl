package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TriggeringPermanentsController is "that creature's controller" for the
// permanent the trigger's event named: who controls it as the ability
// resolves, or who last controlled it once it has left (CR 608.2h). A stolen
// creature that died goes to its owner's graveyard, and a token that died is
// nowhere, so neither can be read off the card. False when that player is out
// of the game.
func TriggeringPermanentsController(g *game.Game, item *game.StackItem) (uuid.UUID, bool) {
	ctx := NewContext(g, item)
	player := ctx.Trigger().Event.Actor
	if info, ok := ctx.TriggeringPermanent(); ok && info.Controller != uuid.Nil {
		player = info.Controller
	}
	p := g.PlayerByIDForEffect(player)
	return player, p != nil && !p.Eliminated
}

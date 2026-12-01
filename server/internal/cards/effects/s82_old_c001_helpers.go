package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ReturnAllCardsExiledWithToTheBattlefield is "return all cards exiled with
// <this> to the battlefield under their owners' control" (Helvault, Admonition
// Angel): every card linked to the object the ability came from, read as that
// object last existed (CR 607.2a, 608.2h), put onto the battlefield together as
// one entry (CR 603.6a), each under its owner's control.
func ReturnAllCardsExiledWithToTheBattlefield(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	if len(ids) == 0 {
		return nil
	}
	return ReturnFromExileTogether{Targets: ids}.Apply(ctx)
}

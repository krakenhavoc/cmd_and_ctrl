package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_play_permission_shapes_helpers.go — shared bodies of the S82
// play-permission-shapes seam cards (#5458): Hedonist's Trove's linked
// graveyard exile.

// ExileTargetPlayersGraveyardLinked exiles every card in the graveyard of
// each legal player target, as one exile LINKED to the resolving item's
// source object (CR 607.2a, ExileLinkedKeyedForEffect), so each card
// carries Card.ExiledWith and a "cards exiled with this" permission
// (PermissionFilter.ExiledWithSource) can name it. A target that is no
// longer legal exiles nothing (CR 608.2b). A source that left and came
// back before the ability resolved is a new object (CR 400.7): the cards
// are still exiled, linked to the object the ability came from.
func ExileTargetPlayersGraveyardLinked(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	link, _ := ctx.SourceRef()
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		p := g.PlayerByIDForEffect(t.ID)
		if p == nil || p.Graveyard == nil || len(p.Graveyard.Cards) == 0 {
			continue
		}
		ids := make([]uuid.UUID, 0, len(p.Graveyard.Cards))
		for _, c := range p.Graveyard.Cards {
			ids = append(ids, c.InstanceID)
		}
		if err := g.ExileLinkedKeyedForEffect(link, ids, game.KeyedTail{}); err != nil {
			return err
		}
	}
	return nil
}

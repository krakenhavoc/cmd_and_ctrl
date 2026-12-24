package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// exiled_with_linked.go — #7670: the linked forms of shared exile bodies,
// for the cards whose other ability reads "the exiled card" back off the
// event log (B27ExiledWith). The exile stamps Card.ExiledWith (CR 607.2a),
// which is what the table shows a player and what the bot reads. The card
// itself keeps reading the log: a table saved before the stamp has exiled
// cards with none, and they must still count.

// ExileTargetCardsLinked is ExileTargetCards, the exile linked to the
// resolving item's source object.
func ExileTargetCardsLinked(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard && t.ID != uuid.Nil {
			ids = append(ids, t.ID)
		}
	}
	link, _ := ctx.SourceRef()
	return g.ExileLinkedKeyedForEffect(link, ids, game.KeyedTail{})
}

// ExileTopLinked is "exile the top n cards of <player>'s library", linked to
// the resolving item's source object. `perm`, when set, is a permission the
// item's controller gets to play the cards; `then` is told the cards that
// reached exile.
func ExileTopLinked(ctx *Context, player uuid.UUID, n int, perm *game.CastPermission, then game.KeyedTail) error {
	link, _ := ctx.SourceRef()
	return ctx.Game.ExileTopLinkedKeyedForEffect(link, player, ctx.Controller(), n, perm, then)
}

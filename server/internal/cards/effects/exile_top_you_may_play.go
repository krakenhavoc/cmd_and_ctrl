package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ImpulseWindow is how long ExileTopYouMayPlay's grant lasts.
type ImpulseWindow uint8

const (
	// ImpulseThisTurn: "you may play it this turn" (the grant's zero
	// duration).
	ImpulseThisTurn ImpulseWindow = iota
	// ImpulseUntilEndOfYourNextTurn: "until the end of your next turn,
	// you may play it" (ExileTopNUntilYourNextTurn).
	ImpulseUntilEndOfYourNextTurn
	// ImpulseWhileExiledWithSource: "you may play that card for as long
	// as it remains exiled", the cards linked to the item's source
	// (ExileTopLinked) for a later row of the same card to read back
	// (Valakut Exploration's end-step sweep, #8460). The link is keyed by
	// the source and the item's label, so no other source's step reads
	// it, and two of the same source's items only add to it.
	ImpulseWhileExiledWithSource
	// ImpulseLinkedBySourceStatic: "exile the top N cards of your
	// library", linked to the item's source, with no grant of its own: a
	// static of the source plays them from among the cards exiled with it
	// (Theater of Horrors' gated "play cards exiled with this
	// enchantment", #8680). The cards move as ImpulseWhileExiledWithSource
	// moves them, and nothing is stamped on them.
	ImpulseLinkedBySourceStatic
)

// ExileTopYouMayPlay is impulse draw as a Do step: "exile the top N
// cards of your library; you may play them <window>" (Stella Lee, Wild
// Card, #8129). The library is the item's controller's, and so is the
// grant: play, not cast, so a land among them may be played.
//
// Its footprint (game.FootprintImpulseExile) touches the controller's
// library beyond a draw from its top and moves the cards to exile. The
// play permission it stamps is on the cards it exiled, which no other
// step in the vocabulary names or reads.
type ExileTopYouMayPlay struct {
	N      int
	Window ImpulseWindow
}

func (s ExileTopYouMayPlay) Apply(ctx *Context) error {
	if s.N <= 0 {
		return nil
	}
	switch s.Window {
	case ImpulseUntilEndOfYourNextTurn:
		return ExileTopNUntilYourNextTurn(ctx, s.N)
	case ImpulseWhileExiledWithSource:
		return ExileTopLinked(ctx, ctx.Controller(), s.N, &game.CastPermission{
			Duration: game.WhileInZoneDuration(),
		}, game.KeyedTail{})
	case ImpulseLinkedBySourceStatic:
		return ExileTopLinked(ctx, ctx.Controller(), s.N, nil, game.KeyedTail{})
	default:
		you := ctx.Controller()
		return ExileTopWithPermission{From: you, GrantTo: you, N: s.N}.Apply(ctx)
	}
}

// Footprint: the controller's impulse exile; a row that exiles nothing,
// or names a window this does not know, declares none.
func (s ExileTopYouMayPlay) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintImpulseExile, N: s.N}, s.N > 0 && s.Window <= ImpulseLinkedBySourceStatic
}

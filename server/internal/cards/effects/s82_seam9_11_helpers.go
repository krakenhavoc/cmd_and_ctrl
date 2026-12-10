package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_11_helpers.go — S82 GAP9 seam S9-11 (#6479): helpers for the
// cards cast as though they were another card that S8-25 left.

// ExileUntilNonlandMayCastFreeAsAnotherCard is Imaginary Friends' chaos
// ability: "exile cards from the top of your library until you reveal a
// nonland card. You may cast that card without paying its mana cost, but
// only as another card following this plane's first ability. Put the rest
// on the bottom of your library in a random order." The cast-as permission
// is the source's own at `slot` (game.OfferCastAsAnotherCardFreeForEffect).
func ExileUntilNonlandMayCastFreeAsAnotherCard(ctx *Context, slot int, sourceName string) error {
	t := ctx.ItemTail(s911ExiledHit)
	t.N = slot
	t.Words = []string{sourceName}
	return ctx.Game.MillToZoneKeyedForEffect(ctx.Controller(), 0, game.ZoneExile, UntilNonland, t)
}

// s911ExiledHit is the run's "then": the cards exiled other than the
// nonland card go to the bottom in a random order, and the nonland card
// is offered as another card. An on-disk key.
var s911ExiledHit = CardTail("imaginary-friends/after-exile", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	g := ctx.Game
	hit := uuid.Nil
	if last := o.IDs[len(o.IDs)-1]; true {
		if c, ok := g.LookupCardForEffect(last); ok && !c.IsLand() {
			hit = last
		}
	}
	var rest []uuid.UUID
	for _, id := range o.IDs {
		if id != hit {
			rest = append(rest, id)
		}
	}
	if len(rest) > 0 {
		if err := g.PutOnBottomInRandomOrderForEffect(ctx.Controller(), game.ZoneExile, rest); err != nil {
			return err
		}
	}
	if hit == uuid.Nil {
		return nil
	}
	name := ""
	if len(o.Tail.Words) > 0 {
		name = o.Tail.Words[0]
	}
	g.OfferCastAsAnotherCardFreeForEffect(ctx.Controller(), ctx.Source(), o.Tail.N, hit, name)
	return nil
})

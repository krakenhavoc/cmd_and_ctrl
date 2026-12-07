package effects

// s82_seam9_22_helpers.go — S82 GAP9 seam S9-22 (#6479), one-offs: zones,
// emblems and printed facts. The pieces the batch h036 cards share.

// IntensifyThisCard is "this card intensifies (by N)" said by a card that
// is not a permanent: Summitfest Closing Ceremony's covercast, which
// triggers while the card is a spell on the stack. Intensity is a
// perpetual mark of the CARD (game.IntensifyForEffect), so the card
// intensifies wherever it is when the ability resolves. N <= 0 does
// nothing.
type IntensifyThisCard struct{ N int }

func (s IntensifyThisCard) Apply(ctx *Context) error {
	if ctx.Item == nil {
		return nil
	}
	ctx.Game.IntensifyForEffect(intensifySourceName(ctx), s.N, ctx.Source())
	return nil
}

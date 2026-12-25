package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// split_half.go is Config.SplitHalfCasts (#7879): a cast of a split card's
// front half is read as that half.

// layoutSplit is Scryfall's layout for a split card, a Room included, as
// CardView.Layout spells it (game.LayoutSplit; a policy may not import the
// game package).
const layoutSplit = "split"

// castCard is the card as the spell a cast's params announce: the face it
// names (castFaceOf), or a split card's front half (frontHalfOf). A fused
// cast (CR 702.102a) sends face 0 too and is both halves, which is what the
// card in hand already shows.
func (st *state) castCard(cp castParams) *protocol.CardView {
	card := st.castSource(cp.InstanceID)
	if st.splitHalfCasts && cp.Face == 0 && !cp.Fuse {
		return frontHalfOf(card)
	}
	return st.withFacePurpose(card, castFaceOf(card, cp.Face), cp.Face)
}

// frontHalfOf is a split card as its front half alone. Off the stack and
// the battlefield the view joins both halves' costs and types (CR 709.4b),
// so Commit // Memory read as a ten-mana spell and Incubation // Incongruity
// as an instant. The card's own purpose, rows, modes and targets are the
// front half's already, so they stay. Any other card is itself.
func frontHalfOf(c *protocol.CardView) *protocol.CardView {
	if c == nil || c.Layout != layoutSplit || c.ActiveFace != 0 || len(c.Faces) < 2 {
		return c
	}
	f := &c.Faces[0]
	out := *c
	out.Name, out.TypeLine, out.ManaCost = f.Name, f.TypeLine, f.ManaCost
	return &out
}

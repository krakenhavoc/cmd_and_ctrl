package game

import "github.com/google/uuid"

// sleeved_transformed.go — a transform card its own front face shuffles
// into a library "transformed" (Plant a Sapling // Fully-Grown Treefolk, a
// Mystery Booster 2 playtest card):
//
//	Front: "Search your library for a basic land card, reveal it, put it
//	        into your hand, then shuffle this spell into its owner's library
//	        transformed. (For playtesting purposes, put it into its sleeve
//	        upside down.)"
//	Back:  "(You can't cast this face unless it's been transformed by the
//	        front face.)"
//
// The rules have no such state: a double-faced card outside the battlefield
// and the stack has only its front face's characteristics (CR 712.8a: "While
// a double-faced card is outside the game or in a zone other than the
// battlefield or stack, it has only the characteristics of its front face"),
// and a nonmodal double-faced spell is cast front face up (CR 712.11). The
// playtest card prints the exception: the card is put in its sleeve upside
// down, so from then on it shows its back face wherever it is, and that
// back face is the one it is cast as.
//
// It is one flag on the card, Card.SleevedTransformed, set as the resolving
// front face lands in the library (SleeveTransformedInLibraryForEffect) and
// never cleared. Every zone change keeps it (MoveCard resets the face to
// restingFace, the back face for such a card), and the cast path reads it:
// CastableFaces offers the back face alone and faceForCastLocked casts an
// unset face as the back. A card without the flag is untouched, so the back
// face of every other transform card is still never cast from a hand.
//
// Hidden zones stay hidden (CR 712.7): the face that is up rides the card
// view, which an opponent who does not know the card never receives.

// sleevedBackFace reports whether c is a sleeved-transformed transform card
// with a back face to show.
func (c *Card) sleevedBackFace() bool {
	return c.SleevedTransformed && c.Layout == LayoutTransform && len(c.Faces) > 1
}

// restingFace is the face c shows outside the battlefield and the stack:
// the front face (CR 712.8a), or the back face of a sleeved-transformed
// card.
func (c *Card) restingFace() int {
	if c.sleevedBackFace() {
		return 1
	}
	return 0
}

// SleeveTransformedInLibraryForEffect turns the transform card `cardID`,
// in its owner's library, back face up for good: Plant a Sapling's "shuffle
// this spell into its owner's library transformed", after the spell has
// been put there. Reports whether it did: false for a card that is not in a
// library (a replacement sent it elsewhere) or is not a transform card with
// a back face. The library's knowers are untouched: the face is as hidden as
// the card.
//
// Caller must hold g.mu (write).
func (g *Game) SleeveTransformedInLibraryForEffect(cardID uuid.UUID) bool {
	for _, p := range g.Seats {
		if p == nil || p.Library == nil {
			continue
		}
		for i := range p.Library.Cards {
			c := &p.Library.Cards[i]
			if c.InstanceID != cardID {
				continue
			}
			if c.Layout != LayoutTransform || len(c.Faces) < 2 {
				return false
			}
			c.SleevedTransformed = true
			c.SetFace(1)
			return true
		}
	}
	return false
}

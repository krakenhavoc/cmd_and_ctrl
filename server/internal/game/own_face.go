package game

import (
	"reflect"
	"strings"
)

// own_face.go — the faces of the CARD a permanent is represented by, as
// opposed to the face it shows (#9425, ADR 0043 amendment 2026-12-28).
//
// CR 712.9 lets a permanent transform when it is REPRESENTED by a
// double-faced card, and its example is a Kruin Outlaw that Cytoshape made
// a copy of Elite Vanguard: Moonmist turns the card over, the permanent is
// still an Elite Vanguard that turn, and it is Terror of Kruin Pass once the
// copy ends. The flat printed fields can't say so, since a copy overwrites
// Layout, Faces and ActiveFace with the copied object's.
//
// The card's own faces are in the values stashed under the copy, so these
// readers and the one writer go there. A question about the card ("is it
// double-faced", "which face is up", "turn it over") asks here; a question
// about what the permanent looks like (its copiable values, its catalog key,
// its mana value) reads the flat fields.

// ownValues is the stash holding the values of the permanent's own card, or
// nil when the flat printed fields are its own: PrintedSelf under a copy,
// and FullTextBase under a full-text overlay alone (CR 612.6).
//
// A merged permanent (CR 730.2) stashes its carrier's values in PrintedSelf,
// and it is the merged values that turn over (CR 730.2i), so for one of
// those only a later copy or overlay counts.
func (c *Card) ownValues() *PrintedValues {
	if len(c.MergedFrom) > 0 {
		if c.DurationCopyBase != nil {
			return c.DurationCopyBase
		}
		return c.FullTextBase
	}
	if c.PrintedSelf != nil {
		return c.PrintedSelf
	}
	return c.FullTextBase
}

// OwnFaces returns the layout, the printed faces and the face that is up of
// the card `c` is represented by, whatever copy effect the permanent is
// under. For everything that is not a copy they are Card.Layout, Card.Faces
// and Card.ActiveFace. The faces are shared, not copied: read only.
func OwnFaces(c Card) (layout string, faces []Face, active int) {
	return c.ownFaces()
}

// ownFaces is OwnFaces without the copy of the card.
func (c *Card) ownFaces() (layout string, faces []Face, active int) {
	if own := c.ownValues(); own != nil {
		return own.Layout, own.Faces, own.ActiveFace
	}
	return c.Layout, c.Faces, c.ActiveFace
}

// turnToFace puts face `to` of the card itself up. With no copy on the
// permanent that is SetFace. Under one, the card turns over beneath it and
// the permanent goes on showing the copied values (CR 712.18): every stash
// that holds the card's own values turns, so the copy ends on the new face,
// and an entry copy between the two is left alone.
func (c *Card) turnToFace(to int) {
	own := c.ownValues()
	if own == nil {
		c.SetFace(to)
		return
	}
	was, now := *own, own.onFace(to)
	for _, stash := range []**PrintedValues{&c.PrintedSelf, &c.DurationCopyBase, &c.FullTextBase} {
		if *stash != nil && reflect.DeepEqual(**stash, was) {
			v := now.Clone()
			*stash = &v
		}
	}
}

// onFace is the values with face i up.
func (v PrintedValues) onFace(i int) PrintedValues {
	var c Card
	c.setPrintedValues(v)
	c.SetFace(i)
	return printedValuesOf(c)
}

// shownFace is the index of the face whose text the permanent shows. For a
// copy of a back face, which has no faces of its own, it is the one the
// catalog identity names (singleFaced writes "<oracle id>#1").
func (c *Card) shownFace() int {
	if c.ActiveFace != 0 {
		return c.ActiveFace
	}
	id := c.OracleID
	if id == "" {
		id = c.TokenKey
	}
	if strings.HasSuffix(id, "#1") {
		return 1
	}
	return 0
}

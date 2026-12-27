package game

import (
	"slices"

	"github.com/google/uuid"
)

// borrowed_face.go — a card that takes ANOTHER card as its back face
// (S82 GAP12, Werewhat; owner answer Q36 in docs/rulings/un-readings.md).
//
//	"As Werewhat enters the battlefield, you may exile a creature card from
//	 your graveyard or hand. If you do, that card becomes this creature's
//	 back face and that back face has nightbound."
//
// Q36's reading: the exiled card stays in exile the whole time; the
// permanent's back face uses that card's face; when the permanent leaves
// the battlefield the card stays in exile and the permanent leaves alone.
//
// # The representation
//
// The host is a single-faced card (Faces nil). Borrowing gives it ADR
// 0034's two-face shape for as long as it is on the battlefield: Layout
// becomes "transform", Faces[0] is the host's own printed values and
// Faces[1] is the exiled card's front face as it sat in exile (CR 712.8a:
// a card in exile has only its front face's characteristics). Every
// double-faced reader then works unchanged: SetFace materialises the face
// that is up, CanTransform sees a transforming double-faced permanent (CR
// 712.9), daybound and nightbound turn it over (CR 702.145), and its mana
// value while back face up is its front face's (CR 712.8e).
//
// Two things the two-face shape cannot say on its own ride on each face's
// Borrow (FaceBorrow), all plain data:
//
//   - WHICH catalog row the back face's abilities come from. A printed back
//     face keys as "<oracle id>#1"; a borrowed one keys as the exiled card's
//     own catalog key (underlyingTextKeyOf), so it has that card's abilities.
//   - WHICH printing its art comes from. The card's ScryfallID is the
//     host's; the back face's art is the exiled card's (ArtScryfallID), and
//     the wire carries it per face (CardFaceView.ScryfallID).
//
// Each face also records the printed-text facts the importer read off its
// own text (PrintsTapAbility and the PrintedFact family), because the host's
// faces carry no oracle text for SetFace to re-read them from.
//
// The exiled card is not linked to, moved or changed: it is an ordinary card
// in exile, and anything may later move it. The back face is a copy of its
// face's values taken as the host entered, so the host keeps it whatever
// happens to the card (Q36: the back face "uses that card's face"; the card
// does not travel with the permanent).
//
// # Leaving the battlefield
//
// MoveCard drops the borrowed face on every move off the battlefield
// (dropBorrowedFace): the host returns to the single-faced card it was,
// front face up, and the borrowed card stays in exile (Q36).

// FaceBorrow is the borrowed-face data on one face of a host that took
// another card as its back face. Set on BOTH faces of such a host, never on
// a printed face; the zero value on every face of every other card.
type FaceBorrow struct {
	// Borrowed marks a face of a host that borrowed: true on both.
	Borrowed bool `json:"borrowed,omitempty"`

	// CatalogKey is the catalog row this face's abilities come from: the
	// exiled card's own key, on the back face. Empty on the host's front
	// face, which keys as the host always does.
	CatalogKey string `json:"catalogKey,omitempty"`

	// ArtScryfallID is the printing this face's art is drawn from: the
	// exiled card's, on the back face. Empty on the front face, whose art is
	// the card's own ScryfallID.
	ArtScryfallID string `json:"artScryfallId,omitempty"`

	// HostLayout is the layout the host had before it borrowed (the printed
	// one, "normal" for Werewhat), restored when the borrowed face is
	// dropped. On the front face.
	HostLayout string `json:"hostLayout,omitempty"`

	// The printed-text facts of this face, as the importer read them off
	// the card the face comes from (deck.go). SetFace copies them onto the
	// card in place of re-reading the face's text.
	PrintsTapAbility bool        `json:"printsTapAbility,omitempty"`
	ManaAbilityText  PrintedFact `json:"manaAbilityText,omitempty"`
	NoAbilitiesText  PrintedFact `json:"noAbilitiesText,omitempty"`
	KeywordsOnlyText PrintedFact `json:"keywordsOnlyText,omitempty"`
	WarpText         PrintedFact `json:"warpText,omitempty"`
	FlashbackText    PrintedFact `json:"flashbackText,omitempty"`
	ArtifactTextRef  PrintedFact `json:"artifactTextRef,omitempty"`
}

// EntryBackFace is ReplacementEvent.EntersWithBackFace: the permanent enters
// with Card (a card in exile) as its back face, and that back face has
// Keywords as well as its own ("that back face has nightbound"). Plain data,
// immutable once written.
type EntryBackFace struct {
	Card     uuid.UUID `json:"card"`
	Keywords []string  `json:"keywords,omitempty"`
}

// faceBorrowFacts is the printed-text facts of c as it is now.
func faceBorrowFacts(c *Card) FaceBorrow {
	return FaceBorrow{
		Borrowed:         true,
		PrintsTapAbility: c.PrintsTapAbility,
		ManaAbilityText:  c.ManaAbilityText,
		NoAbilitiesText:  c.NoAbilitiesText,
		KeywordsOnlyText: c.KeywordsOnlyText,
		WarpText:         c.WarpText,
		FlashbackText:    c.FlashbackText,
		ArtifactTextRef:  c.ArtifactTextRef,
	}
}

// applyFacts writes the face's recorded printed-text facts onto c.
func (b *FaceBorrow) applyFacts(c *Card) {
	c.PrintsTapAbility = b.PrintsTapAbility
	c.ManaAbilityText = b.ManaAbilityText
	c.NoAbilitiesText = b.NoAbilitiesText
	c.KeywordsOnlyText = b.KeywordsOnlyText
	c.WarpText = b.WarpText
	c.FlashbackText = b.FlashbackText
	c.ArtifactTextRef = b.ArtifactTextRef
}

// faceOfCard is c's face that is up, as a Face: the flat printed fields
// (which ARE Faces[ActiveFace], see Card.Faces) with the face's text and
// the card's keywords.
func faceOfCard(c *Card) Face {
	f := Face{
		Name:              c.Name,
		TypeLine:          c.TypeLine,
		ManaCost:          c.ManaCost,
		Colors:            append([]string(nil), c.Colors...),
		Power:             c.Power,
		Toughness:         c.Toughness,
		VariableToughness: c.VariableToughness,
		PTCDADropped:      c.PTCDADropped,
		StartingLoyalty:   c.StartingLoyalty,
		StartingDefense:   c.StartingDefense,
		Keywords:          append([]string(nil), c.Keywords...),
	}
	if c.ActiveFace >= 0 && c.ActiveFace < len(c.Faces) {
		f.OracleText = c.Faces[c.ActiveFace].OracleText
	}
	return f
}

// borrowBackFace makes src's face that is up the back face of c, with
// `keywords` added to it. Reports whether it did: false when c already has
// faces (only a single-faced card can take a back face this way) or src is
// c itself.
//
// c's face that is up stays up. A caller on the battlefield follows with a
// layer-staleness mark, as for any SetFace.
func (c *Card) borrowBackFace(src *Card, keywords []string) bool {
	if len(c.Faces) != 0 || src == nil || src.InstanceID == c.InstanceID {
		return false
	}
	front := faceOfCard(c)
	fb := faceBorrowFacts(c)
	fb.HostLayout = c.Layout
	front.Borrow = fb

	back := faceOfCard(src)
	for _, k := range keywords {
		if !slices.Contains(back.Keywords, k) {
			back.Keywords = append(back.Keywords, k)
		}
	}
	bb := faceBorrowFacts(src)
	bb.CatalogKey = CatalogKey(*src)
	bb.ArtScryfallID = src.ScryfallID
	back.Borrow = bb

	c.Faces = []Face{front, back}
	c.Layout = LayoutTransform
	c.ActiveFace = 0
	return true
}

// hasBorrowedFace reports whether c is a host showing a borrowed back face's
// two-face shape.
func (c *Card) hasBorrowedFace() bool {
	return len(c.Faces) == 2 && c.Faces[0].Borrow.Borrowed
}

// dropBorrowedFace returns a host to the single-faced card it was: front
// face up, its own layout, no faces. A no-op for every other card.
func (c *Card) dropBorrowedFace() {
	if !c.hasBorrowedFace() {
		return
	}
	layout := c.Faces[0].Borrow.HostLayout
	c.SetFace(0)
	c.Faces = nil
	c.ActiveFace = 0
	c.Layout = layout
}

// borrowedFaceKey is the catalog key of c's face that is up when that face
// is a borrowed one, and "" otherwise.
func borrowedFaceKey(c *Card) string {
	if c.ActiveFace <= 0 || c.ActiveFace >= len(c.Faces) {
		return ""
	}
	return c.Faces[c.ActiveFace].Borrow.CatalogKey
}

// BorrowedFaceArt is the printing the art of c's face `face` is drawn from
// when that face is borrowed from another card, and "" for every other face
// (whose art is the card's own ScryfallID). For the wire (CardFaceView).
func BorrowedFaceArt(c *Card, face int) string {
	if face < 0 || face >= len(c.Faces) {
		return ""
	}
	return c.Faces[face].Borrow.ArtScryfallID
}

// applyEntersWithBackFaceLocked is the battlefield landing's half of
// ReplacementEvent.EntersWithBackFace: the permanent that has just arrived
// takes the exiled card as its back face. Before the zone-move event, so
// daybound's "enters transformed" at night (dayNightEntryLocked) turns it
// over as it arrives, and before EventETB. Nothing when the card is no
// longer in exile: "that card" is gone and there is no back face.
//
// Caller must hold g.mu in write mode.
func (g *Game) applyEntersWithBackFaceLocked(cardID uuid.UUID, bf *EntryBackFace) {
	if bf == nil {
		return
	}
	c := findBattlefieldCard(g, cardID)
	if c == nil {
		return
	}
	z, pos := g.locateCardLocked(bf.Card)
	if z == nil || z.Kind != ZoneExile || pos < 0 {
		return
	}
	src := z.Cards[pos]
	if c.borrowBackFace(&src, bf.Keywords) {
		c.effective = nil
		g.layerVersion.Add(1)
	}
}

package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// play_land_faces.go — "you may play it" over one card, when it is played
// as a land while the effect resolves (CR 608.2g). A modal double-faced card
// with a land on both faces is played as either (CR 712.12, #9151), so the
// faces are asked about one at a time. Hideaway asks in its own words and
// under its own keys (hideaway.go); every other card uses playItLand.

// landFacesOf are the faces a card can be played as when it is played as a
// land: each land face of a modal double-faced card (CR 712.12), or the
// card's one land face.
func landFacesOf(c game.Card) []int {
	var out []int
	for _, f := range c.CastableFaces() {
		up := c
		if c.FaceCount() > 1 {
			up.SetFace(f)
		}
		if up.IsLand() {
			out = append(out, f)
		}
	}
	return out
}

// landOfferWords is how an offer of a land speaks: the name it uses when its
// source is gone, the answer that plays nothing, and whether only the player
// asked may read it.
type landOfferWords struct {
	fallback, decline string
	private           bool
}

// sourceName is the name an answer's follow-up question starts with.
func (w landOfferWords) sourceName(g *game.Game, source uuid.UUID) string {
	if src, ok := g.LookupCardForEffect(source); ok {
		return src.Name
	}
	// A plane is not in a zone the lookup reads (Quicksilver Sea).
	if src, ok := g.FaceUpPlanarCardForEffect(source); ok {
		return src.Name
	}
	return w.fallback
}

// offerLandFaces offers a card for a land play during the resolution, one
// face at a time: `then` declining the front of a land with a land on its
// back offers the back (answerFirstLandFace). A player with no land drop
// left, or on someone else's turn, is not asked (CR 305.2b, 305.3).
func offerLandFaces(g *game.Game, player, source, id uuid.UUID, name string, w landOfferWords, then game.MayCastThen) {
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return
	}
	faces := landFacesOf(c)
	if len(faces) == 0 {
		return
	}
	if len(faces) > 1 {
		w.decline = "Not this side"
	}
	offerLandFace(g, player, source, c, faces[0], name, w, then)
}

// offerLandFace asks about one face, by its name.
func offerLandFace(g *game.Game, player, source uuid.UUID, c game.Card, face int, name string, w landOfferWords, then game.MayCastThen) {
	if !g.CanPlayLandFaceDuringResolutionForEffect(player, c.InstanceID, face) {
		return
	}
	if c.FaceCount() > 1 {
		c.SetFace(face)
	}
	_ = g.QueueMayCastKeyedForEffect(game.MayCastPrompt{
		Chooser:      player,
		Source:       source,
		Card:         c.InstanceID,
		Question:     name + " — play " + c.Name + "?",
		AcceptLabel:  "Play it",
		DeclineLabel: w.decline,
		Private:      w.private,
	}, then, nil)
}

// answerFirstLandFace answers offerLandFaces' question: accepting plays the
// first land face, and declining asks about the second, if there is one,
// under `other`.
func answerFirstLandFace(g *game.Game, r game.MayCastAnswer, w landOfferWords, other game.MayCastThen) error {
	c, ok := g.LookupCardForEffect(r.Card)
	if !ok {
		return nil
	}
	faces := landFacesOf(c)
	if len(faces) == 0 {
		return nil
	}
	if r.Accepted {
		_, err := g.PlayLandFaceDuringResolutionForEffect(r.Chooser, r.Card, faces[0])
		return err
	}
	if len(faces) > 1 {
		offerLandFace(g, r.Chooser, r.Source, c, faces[1], w.sourceName(g, r.Source), w, other)
	}
	return nil
}

// answerOtherLandFace answers the question about the second land face.
func answerOtherLandFace(g *game.Game, r game.MayCastAnswer) error {
	c, ok := g.LookupCardForEffect(r.Card)
	if !ok || !r.Accepted {
		return nil
	}
	faces := landFacesOf(c)
	if len(faces) < 2 {
		return nil
	}
	_, err := g.PlayLandFaceDuringResolutionForEffect(r.Chooser, r.Card, faces[1])
	return err
}

// playItLandWords words the land half of a plain "you may play it": a card
// not played stays where it is, on top of the library or in exile.
func playItLandWords(g *game.Game, id uuid.UUID) landOfferWords {
	w := landOfferWords{fallback: "The effect", decline: "Leave it where it is"}
	if z := g.FindCardZoneForEffect(id); z != nil {
		switch z.Kind {
		case game.ZoneExile:
			w.decline = "Leave it in exile"
		case game.ZoneLibrary:
			w.decline = "Leave it on top"
		}
	}
	return w
}

// offerPlayItLand offers a card everyone can see for a land play during the
// resolution, as any of its land faces.
func offerPlayItLand(g *game.Game, player, source, id uuid.UUID, name string) {
	offerLandFaces(g, player, source, id, name, playItLandWords(g, id), playItLand)
}

// playItLand and playItOtherLand answer offerPlayItLand's questions about
// the first and the second land face. On-disk keys: never renamed, never
// reused.
var playItLand = game.RegisterMayCastThen("may-cast/play-it-land", func(g *game.Game, r game.MayCastAnswer) error {
	return answerFirstLandFace(g, r, playItLandWords(g, r.Card), playItOtherLand)
})

var playItOtherLand = game.RegisterMayCastThen("may-cast/play-it-other-land", answerOtherLandFace)

// playItLandAfterCast runs once the spell half of "you may play it" is
// answered: a card that was not cast and is also a land is offered as one.
// Carry is the card. An on-disk key: never renamed, never reused.
var playItLandAfterCast = game.RegisterChooseCardsThen("resolution-cast/play-it-land-after-cast", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) > 0 || len(r.Carry) == 0 {
		return nil
	}
	id := r.Carry[0]
	offerPlayItLand(g, r.Chooser, r.Source, id, playItLandWords(g, id).sourceName(g, r.Source))
	return nil
})

// offerRevealedTopFree is "you may play that card without paying its mana
// cost" for the revealed top card of player's library, offered as the
// ability resolves (CR 608.2g): as a spell when one of its faces is one,
// then, if it isn't cast, as a land. A card not played stays on top.
func offerRevealedTopFree(g *game.Game, player, source, id uuid.UUID, name string) {
	perm := AnySpell.On(g.FreeCastFromLibraryPermission(player, source, name))
	perm.LapseOnPass = game.LapseStaysInHand
	if len(FreeCastCandidates(g, &perm, []uuid.UUID{id})) == 0 {
		offerPlayItLand(g, player, source, id, name)
		return
	}
	g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      player,
		Source:       source,
		Reason:       name,
		Cards:        []uuid.UUID{id},
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Leave it on top",
		Then:         playItLandAfterCast,
		Carry:        []uuid.UUID{id},
	})
}

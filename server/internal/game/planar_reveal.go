package game

import (
	"slices"

	"github.com/google/uuid"
)

// planar_reveal.go — revealing cards from the planar deck, for the
// phenomena that do it (Interplanar Tunnel, Spatial Merging; ADR 0216
// slice 5, GAP7 seam S7-01, #6479):
//
//	"reveal cards from the top of your planar deck until you reveal five
//	 plane cards. Put a plane card from among them on top of your planar
//	 deck, then put the rest of the revealed cards on the bottom in a
//	 random order."
//	"reveal cards from the top of your planar deck until you reveal two
//	 plane cards. Simultaneously planeswalk to both of them. Put all other
//	 cards revealed this way on the bottom of your planar deck in any
//	 order."
//
// A revealed card stays where it is until the card moves it; it becomes
// known to every player (a reveal is public), and each one is announced
// by name (EventPlanarReveal), because the planar deck is on nobody's
// wire and the log could not name it otherwise. The planar deck is the
// communal one (CR 901.15c).

// EventPlanarReveal — a card of the planar deck was revealed. Actor is
// the player revealing, CardID the card, PublicNames its name.
const EventPlanarReveal EventKind = "planar_reveal"

// RevealPlanarCardsUntilPlanesForEffect reveals cards from the top of the
// planar deck until `n` plane cards are revealed or the deck runs out,
// and returns the revealed cards' IDs, top first. Nothing moves. Nil at a
// table not playing Planechase.
//
// Caller must hold g.mu (write).
func (g *Game) RevealPlanarCardsUntilPlanesForEffect(player uuid.UUID, n int) []uuid.UUID {
	if g.Planechase == nil || n <= 0 {
		return nil
	}
	deck := g.planarDeckForLocked(player)
	viewers := make([]uuid.UUID, 0, len(g.Seats))
	for _, p := range g.Seats {
		if p != nil {
			viewers = append(viewers, p.ID)
		}
	}
	var out []uuid.UUID
	planes := 0
	for i := len(deck.Cards) - 1; i >= 0 && planes < n; i-- {
		c := &deck.Cards[i]
		c.AddKnowersAll(viewers)
		out = append(out, c.InstanceID)
		if !isPhenomenonCard(c) {
			planes++
		}
		g.EmitEvent(Event{Kind: EventPlanarReveal, Actor: player, CardID: c.InstanceID, PublicNames: map[uuid.UUID]string{c.InstanceID: c.Name}})
	}
	return out
}

// PlanarDeckCardForEffect is the planar deck's card `id`, or ok false.
//
// Caller must hold g.mu.
func (g *Game) PlanarDeckCardForEffect(id uuid.UUID) (Card, bool) {
	if g.PlanarDeck == nil {
		return Card{}, false
	}
	for _, c := range g.PlanarDeck.Cards {
		if c.InstanceID == id {
			return c, true
		}
	}
	return Card{}, false
}

// PutPlanarCardOnTopRestBottomRandomForEffect is Interplanar Tunnel's
// "put a plane card from among them on top of your planar deck, then put
// the rest of the revealed cards on the bottom in a random order": `top`
// goes on top, every other card of `revealed` still in the planar deck
// goes to the bottom in an order drawn from the planar stream, face down
// and known to nobody again (its place is random).
//
// Caller must hold g.mu (write).
func (g *Game) PutPlanarCardOnTopRestBottomRandomForEffect(top uuid.UUID, revealed []uuid.UUID) {
	if g.Planechase == nil || g.PlanarDeck == nil {
		return
	}
	var rest []Card
	for _, id := range revealed {
		if id == top {
			continue
		}
		if c, err := g.PlanarDeck.Remove(id); err == nil {
			c.ClearKnown()
			rest = append(rest, c)
		}
	}
	if len(rest) > 1 {
		r := g.randForLocked(rngStream{kind: rngStreamPlanarShuffle, player: uuid.Nil})
		r.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	}
	if c, err := g.PlanarDeck.Remove(top); err == nil {
		g.PlanarDeck.PushTop(c)
	}
	for _, c := range rest {
		g.PlanarDeck.PushBottom(c)
	}
}

// PlaneswalkToRevealedForEffect is Spatial Merging's "simultaneously
// planeswalk to both of them": `player` planeswalks (CR 701.31b) away
// from every face-up card, then to each card of `to` still in the planar
// deck instead of to the top card, all of them face up together; the
// next planeswalk leaves them all (CR 901.11c). Only the planar
// controller may planeswalk (CR 701.31a). A replacement of planeswalking
// (#6096, Susan Foreman) applies to it as to any planeswalk, and then the
// replacement's own planeswalk happens instead. Reports whether it
// planeswalked to the cards. The cards it leaves are put on the bottom in
// the order they were turned up: a resolving phenomenon is normally the
// only one.
//
// Caller must hold g.mu (write).
func (g *Game) PlaneswalkToRevealedForEffect(player uuid.UUID, to []uuid.UUID) bool {
	if g.Planechase == nil || g.Planechase.Controller != player || !g.playerInGameLocked(player) {
		return false
	}
	if g.replacePlaneswalkLocked(player) {
		return false
	}
	up := g.planarFaceUpLocked()
	for len(up.Cards) > 0 {
		g.planeswalkAwayFromLocked(player, up.Cards[0].InstanceID)
	}
	moved := false
	for _, id := range to {
		if !slices.ContainsFunc(g.PlanarDeck.Cards, func(c Card) bool { return c.InstanceID == id }) {
			continue
		}
		c, _ := g.PlanarDeck.Remove(id)
		g.PlanarDeck.PushTop(c)
		g.planeswalkToTopLocked(player)
		moved = true
	}
	return moved
}

// PutPlanarCardsOnBottomForEffect puts the planar deck's cards `ids` on
// its bottom one at a time in that order, so the last is the new bottom
// card, face down and known to nobody again.
//
// Caller must hold g.mu (write).
func (g *Game) PutPlanarCardsOnBottomForEffect(ids []uuid.UUID) {
	if g.PlanarDeck == nil {
		return
	}
	for _, id := range ids {
		if c, err := g.PlanarDeck.Remove(id); err == nil {
			c.ClearKnown()
			g.PlanarDeck.PushBottom(c)
		}
	}
}

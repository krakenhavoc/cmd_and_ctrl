package game

import (
	"github.com/google/uuid"
)

// planeswalk_revealed.go is Norn's Seedcore's chaos ability (S82 gap7
// f002, #6479):
//
//	"Whenever chaos ensues, reveal cards from the top of your planar deck
//	 until you reveal a plane card. Planeswalk to it, except don't
//	 planeswalk away from any plane. Put the rest of the revealed cards
//	 on the bottom of your planar deck in any order."
//
// CR 701.31b defines planeswalking as putting each face-up planar card
// on the bottom and then turning the top card face up; this instruction
// changes both halves, so it is its own door rather than a flag on
// PlaneswalkForEffect. The plane it turns up is still the plane the
// player planeswalks to (CR 701.31d, 901.11b): EventPlaneswalkTo fires,
// so "when you planeswalk to" triggers, and every face-up card stays
// face up beside it (CR 901.11c is about a planeswalk that walks away).
//
// The other revealed cards (phenomena: CR 311 makes every non-plane
// planar card one) stay on top of the planar deck, revealed, while the
// player orders them, one keyed pick per card as the bottom order of a
// planeswalk is asked (planeswalk.go), so a table waiting on the order
// is a restore point: the cards never leave a zone.

// planeswalkRevealedBottomPickKey is the order pick's key. An on-disk
// identity: never renamed, never reused.
const planeswalkRevealedBottomPickKey = "planechase/revealed-bottom-order"

var planeswalkRevealedBottomThen OptionPickThen

func init() {
	planeswalkRevealedBottomThen = RegisterOptionPickThen(planeswalkRevealedBottomPickKey, planeswalkRevealedBottomAnswered)
}

// PlaneswalkToRevealedPlaneForEffect is the instruction above for
// `player`: reveal from the top of their planar deck until a plane card,
// turn that card face up without planeswalking away from anything, then
// put the other revealed cards on the bottom in the order the player
// chooses. With no plane card in the deck every card is revealed and
// they all go to the bottom, and nobody planeswalks. ErrInvalidParam when
// the player is not in the game; nothing happens when the table is not
// playing Planechase or the player is not the planar controller, who
// alone may planeswalk (CR 701.31a).
//
// Caller must hold g.mu (write).
func (g *Game) PlaneswalkToRevealedPlaneForEffect(player uuid.UUID) error {
	if !g.playerInGameLocked(player) {
		return ErrInvalidParam
	}
	if !g.mayPlaneswalkLocked(player) {
		return nil
	}
	deck := g.planarDeckForLocked(player)
	if deck == nil || len(deck.Cards) == 0 {
		return nil
	}
	viewers := g.seatIDsLocked()
	var rest []uuid.UUID
	plane := uuid.Nil
	for i := len(deck.Cards) - 1; i >= 0; i-- {
		c := &deck.Cards[i]
		c.AddKnowersAll(viewers)
		if !isPhenomenonCard(c) {
			plane = c.InstanceID
			break
		}
		rest = append(rest, c.InstanceID)
	}
	if plane != uuid.Nil {
		if c, err := deck.Remove(plane); err == nil {
			g.turnPlanarCardFaceUpLocked(player, c)
		}
	}
	g.putRevealedPlanarCardsOnBottomLocked(player, rest)
	return nil
}

// turnPlanarCardFaceUpLocked puts `c`, already taken off the planar
// deck, face up in the command zone: the plane `player` planeswalks to
// (CR 901.11b). Public, like every face-up card in the command zone.
//
// Caller must hold g.mu (write).
func (g *Game) turnPlanarCardFaceUpLocked(player uuid.UUID, c Card) {
	c.AddKnowersAll(g.seatIDsLocked())
	// Its static abilities' CR 613.7 timestamp, as an emblem's is.
	c.EnteredBattlefieldAt = timeNowUnixNano()
	g.planarFaceUpLocked().PushTop(c)
	g.refreshSplitSecondForBoardChangeLocked()
	// CR 901.11: effects that last until a player planeswalks end (S8-07).
	g.endPlayerPlaneswalksDurationsLocked()
	g.EmitEvent(Event{Kind: EventPlaneswalkTo, Actor: player, CardID: c.InstanceID, PublicNames: map[uuid.UUID]string{c.InstanceID: c.Name}})
}

// putRevealedPlanarCardsOnBottomLocked puts the revealed cards `ids`,
// still in the planar deck, on its bottom: asking `player` which goes
// first while there is more than one, the last one on its own. A card no
// longer in the deck is skipped.
//
// Caller must hold g.mu (write).
func (g *Game) putRevealedPlanarCardsOnBottomLocked(player uuid.UUID, ids []uuid.UUID) {
	deck := g.planarDeckForLocked(player)
	if deck == nil {
		return
	}
	var left []uuid.UUID
	var names []string
	for _, id := range ids {
		for _, c := range deck.Cards {
			if c.InstanceID == id {
				left = append(left, id)
				names = append(names, c.Name)
			}
		}
	}
	if len(left) > 1 && g.playerInGameLocked(player) {
		options := make([]ChoiceOption, 0, len(left))
		for _, n := range names {
			options = append(options, ChoiceOption{Label: n + " goes to the bottom next"})
		}
		carry := make([]uuid.UUID, 0, len(left))
		carry = append(carry, player)
		carry = append(carry, left...)
		g.QueueOptionPickForEffect(OptionPickPrompt{
			Chooser:  player,
			Question: "Put the revealed planar cards on the bottom of the planar deck in any order. Which goes to the bottom first?",
			Options:  options,
			ThenKey:  planeswalkRevealedBottomThen,
			Carry:    carry,
		})
		return
	}
	for _, id := range left {
		if c, err := deck.Remove(id); err == nil {
			deck.PushBottom(c)
		}
	}
}

// planeswalkRevealedBottomAnswered puts the chosen card on the bottom and
// asks about the rest. Unanswered (the player left), the first card goes
// first.
func planeswalkRevealedBottomAnswered(g *Game, r OptionPicked) error {
	if g.Planechase == nil || len(r.Carry) < 2 {
		return nil
	}
	player, ids := r.Carry[0], r.Carry[1:]
	deck := g.planarDeckForLocked(player)
	if deck == nil {
		return nil
	}
	var left []uuid.UUID
	for _, id := range ids {
		if deck.Contains(id) {
			left = append(left, id)
		}
	}
	if len(left) == 0 {
		return nil
	}
	pick := 0
	if r.Index >= 0 && r.Index < len(left) {
		pick = r.Index
	}
	if c, err := deck.Remove(left[pick]); err == nil {
		deck.PushBottom(c)
	}
	rest := append(append([]uuid.UUID(nil), left[:pick]...), left[pick+1:]...)
	g.putRevealedPlanarCardsOnBottomLocked(player, rest)
	return nil
}

// seatIDsLocked is every seated player's ID, the viewers of a public
// planar card.
//
// Caller must hold g.mu.
func (g *Game) seatIDsLocked() []uuid.UUID {
	out := make([]uuid.UUID, 0, len(g.Seats))
	for _, p := range g.Seats {
		if p != nil {
			out = append(out, p.ID)
		}
	}
	return out
}

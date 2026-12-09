package game

import "github.com/google/uuid"

// underneath.go — cards underneath a permanent (S82 GAP10 seam S10-12,
// ADR 0235, #6479).
//
// Mountain Mover: "Whenever Mountain Mover enters or attacks, put a Mountain
// card from outside the game underneath it. When Mountain Mover leaves the
// battlefield, put all cards underneath it onto the battlefield."
// Weaponized Scrap's upgrade: "This creature enters covering another
// artifact you control. If it can't, exile it. Ignore the artifact it's
// covering. Anywhere this card goes, cards underneath it also go."
//
// The pile is Card.Underneath: whole cards, in no zone, carried on the card
// they are under wherever it goes (MoveCard leaves the field alone), in the
// snapshot (additive) and on the wire (CardView.underneath). Nothing else
// reads them: they are not in a library, a graveyard or exile, so no search,
// count or target reaches them, which is what "ignore the artifact it's
// covering" asks. Only the doors below put cards there or take them off.
// Nothing here is a field of Game or a func, so the closure census does not
// move.

// underneathHolderLocked is the card `holder` names, wherever it is: in a
// zone, or a token minted and not yet pushed (an entry window's).
func (g *Game) underneathHolderLocked(holder uuid.UUID) *Card {
	if z, pos := g.locateCardLocked(holder); z != nil {
		return &z.Cards[pos]
	}
	for i := range g.enteringTokens {
		if g.enteringTokens[i].InstanceID == holder {
			return &g.enteringTokens[i]
		}
	}
	return nil
}

// CardsUnderneathForEffect is the pile under `holder`, bottom first, as
// copies; none for an object that is gone.
//
// Caller must hold g.mu.
func (g *Game) CardsUnderneathForEffect(holder uuid.UUID) []Card {
	h := g.underneathHolderLocked(holder)
	if h == nil || len(h.Underneath) == 0 {
		return nil
	}
	out := make([]Card, len(h.Underneath))
	copy(out, h.Underneath)
	return out
}

// PutUnderneathFromOutsideForEffect puts cards from `player`'s container
// outside the game (Player.Sideboard; a card a wish minted from the
// collection lands there first, ADR 0198) underneath `holder`, in order: the
// last named is on top. A card no longer there is skipped. It answers how
// many went under; none when the holder is gone.
//
// Caller must hold g.mu (write).
func (g *Game) PutUnderneathFromOutsideForEffect(player, holder uuid.UUID, cardIDs []uuid.UUID) int {
	p := g.playerByIDLocked(player)
	if p == nil || p.Sideboard == nil || g.underneathHolderLocked(holder) == nil {
		return 0
	}
	n := 0
	for _, id := range cardIDs {
		c, err := p.Sideboard.Remove(id)
		if err != nil {
			continue
		}
		c.Controller = c.Owner
		for _, seat := range g.Seats {
			c.AddKnower(seat.ID)
		}
		h := g.underneathHolderLocked(holder)
		h.Underneath = append(h.Underneath, c)
		n++
	}
	return n
}

// CoverWithForEffect is "<holder> enters covering <covered>": the covered
// permanent leaves the battlefield for the pile under holder, with no zone
// change any rule sees (no leaves-the-battlefield trigger: the artifact is
// ignored, not moved). Its battlefield state goes as any departing
// permanent's does (CR 400.7: tapped, counters, damage, attachments). A
// melded or merged permanent goes as its cards. A token is not a card and
// ceases to exist (CR 111.8: a token that has left the battlefield can't move to another zone). False when
// the covered permanent is not on the battlefield, is the holder, or the
// holder is gone.
//
// Caller must hold g.mu (write).
func (g *Game) CoverWithForEffect(holder, covered uuid.UUID) bool {
	if holder == covered || g.underneathHolderLocked(holder) == nil {
		return false
	}
	if _, ok := g.battlefieldCardLocked(covered); !ok {
		return false
	}
	g.battlefieldExitLocked(covered)
	scratch := newZone(ZoneOutside, uuid.Nil)
	if _, err := MoveCard(g.Battlefield, scratch, covered); err != nil {
		return false
	}
	g.layerVersion.Add(1)
	h := g.underneathHolderLocked(holder)
	if h == nil {
		return true
	}
	for _, c := range scratch.Cards {
		if c.IsToken() {
			continue
		}
		c.Controller = c.Owner
		h.Underneath = append(h.Underneath, c)
	}
	return true
}

// TakeUnderneathForEffect takes the whole pile off `holder` and answers it,
// bottom first. The cards are then nowhere until the caller puts them
// somewhere.
//
// Caller must hold g.mu (write).
func (g *Game) TakeUnderneathForEffect(holder uuid.UUID) []Card {
	h := g.underneathHolderLocked(holder)
	if h == nil || len(h.Underneath) == 0 {
		return nil
	}
	pile := h.Underneath
	h.Underneath = nil
	return pile
}

// underneathEntryTail is the rest of PutUnderneathOntoBattlefieldForEffect:
// one card's entry has finished; the next starts.
var underneathEntryTail TailRef

func init() {
	underneathEntryTail = RegisterTail("underneath/onto-battlefield-next", underneathEntryNext)
}

// PutUnderneathOntoBattlefieldForEffect is "put all cards underneath it
// onto the battlefield" (Mountain Mover): the pile under `holder`, wherever
// the holder now is, enters the battlefield under `controller` (CR 110.2a:
// the player who puts it there), each through the ordinary entry (its CR 614
// window, its enters triggers), bottom card first. A card that is not a
// permanent card stays outside the game with its owner (CR 110.4). Each
// waits in its owner's container outside the game only for the span of its
// entry, through the window the card index opens for a card entering from
// there (Game.outsideEntering, ADR 0198's 2026-10-16 amendment).
//
// Caller must hold g.mu (write).
func (g *Game) PutUnderneathOntoBattlefieldForEffect(holder, controller uuid.UUID) error {
	pile := g.TakeUnderneathForEffect(holder)
	if len(pile) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(pile))
	for _, c := range pile {
		p := g.playerByIDLocked(c.Owner)
		if p == nil {
			continue
		}
		if p.Sideboard == nil {
			p.Sideboard = newZone(ZoneOutside, p.ID)
		}
		p.Sideboard.PushTop(c)
		if c.IsPermanent() {
			ids = append(ids, c.InstanceID)
		}
	}
	return underneathEntryNext(g, TailOutcome{Tail: KeyedTail{Ref: underneathEntryTail, Player: controller, Carry: ids}})
}

// underneathEntryNext closes the last card's window and starts the next
// card's entry.
func underneathEntryNext(g *Game, o TailOutcome) error {
	g.outsideEntering = uuid.Nil
	rest := o.Tail.Carry
	for len(rest) > 0 {
		id := rest[0]
		rest = rest[1:]
		if g.outsideCardZoneLocked(id) == nil {
			continue
		}
		g.outsideEntering = id
		return g.startPreparedEntryBatchLocked(
			[]BatchEntry{{CardID: id, From: ZoneOutside}},
			&entryBatch{
				opts:  ZoneEntryOptions{Controller: o.Tail.Player},
				keyed: KeyedTail{Ref: underneathEntryTail, Player: o.Tail.Player, Carry: rest},
			})
	}
	return nil
}

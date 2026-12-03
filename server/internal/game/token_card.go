package game

import "github.com/google/uuid"

// token_card.go — "token cards" (S7-11, #6479): "create four Reassembling
// Skeleton token cards and put them into your graveyard" (Bone Rattler),
// "create three Gunk token cards and shuffle them into target opponent's
// library" (Gunk Slug), "create a Leeches token card and put it into your
// hand" (Leech Medic).
//
// The Comprehensive Rules do not define a token card. These are playtest
// and Un cards, and what they mean is in the words: the object is a CARD,
// made from nothing and put straight into a zone other than the
// battlefield, where a token could not exist (CR 704.5d) and CR 111.8
// would not let it move. So off the battlefield a token card is treated
// like a card: it can be drawn, cast, cycled, discarded and returned, and
// the CR 704.5d sweep leaves it alone. On the battlefield it is a token,
// for every rule and card that asks ("nontoken creature", populate, the
// token count): the token rules of CR 111 apply there, and only there.
//
// # How
//
// The engine reads token status off the printed type line (Card.IsToken),
// so a token card carries Card.TokenCard and its type line is given the
// "Token" supertype as it arrives on the battlefield and loses it as it
// leaves, in MoveCard, the one door every zone change goes through. No
// reader of IsToken needed to change, and the CR 704.5d sweep, which reads
// the same line, never sees a token card off the battlefield.
//
// A token card is made by the conjure path (ConjureSpec.TokenCard): the
// same printed records, the same zones, the same library placement. It is
// not a conjured card (EventConjured does not fire, and Card.Conjured is
// not set); its creation is announced as EventTokenCardCreated, one per
// card. Like a conjured card it was in nobody's deck
// (Card.NotFromStartingDeck).
//
// The object is plain Card data from the moment it exists, so a snapshot
// carries it (snapshotCard.TokenCard) and nothing here is reachable from
// Game as a func.

// syncTokenCardStatus gives a token card the "Token" supertype on the
// battlefield and takes it away anywhere else. A card that is not a token
// card is left alone. Every face carries the same status (withTokenStatus).
func (c *Card) syncTokenCardStatus(onBattlefield bool) {
	if !c.TokenCard {
		return
	}
	c.setPrintedValues(printedValuesOf(*c).withTokenStatus(onBattlefield))
}

func (g *Game) emitTokenCardCreatedLocked(spec ConjureSpec, name string) {
	by := spec.By
	if by == uuid.Nil {
		by = spec.Player
	}
	g.EmitEvent(Event{
		Kind:    EventTokenCardCreated,
		Actor:   by,
		Source:  spec.Source,
		Target:  spec.Player,
		NewZone: spec.Zone,
		Label:   name,
		Amount:  1,
	})
}

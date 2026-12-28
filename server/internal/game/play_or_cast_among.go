package game

import "github.com/google/uuid"

// play_or_cast_among.go — #9256: "You may play lands and cast spells from
// one of those piles. If you cast a spell this way, you cast it without
// paying its mana cost" (Brilliant Ultimatum).
//
// One resolution_cast prompt offers every card at once, under
// MayCastKeywordPlayOrFree. It is the combined offer of
// free_play_from_top.go over several cards: each answer casts one spell
// or plays one land face (CR 608.2g, 712.12), and the prompt stays open
// over the cards left, so the player takes them in any order. The empty
// answer ends it, and so does running out of cards to play. A card not
// taken stays where it is with nothing left over it: each card's
// permission lasts only as long as its place on the prompt.

// MayCastKeywordPlayOrFree is the resolution_cast keyword of that offer.
// An on-disk value, never renamed.
const MayCastKeywordPlayOrFree = "play_or_free"

// MayCastKeywordPlayOrPaid is the same offer with each spell at its own
// cost: "Exile the top two cards of your library. You may play them."
// (Runestone Caverns, #9348). An on-disk value, never renamed.
const MayCastKeywordPlayOrPaid = "play_or_paid"

// OfferPlayOrCastAmongForEffect asks o.Chooser to play the lands and cast
// the spells among o.Cards during the resolution that is offering them.
// o.Permission is stamped over each card on its own, so one cast doesn't
// end the offer of the others; it should be CastOnly, since a land is
// played through the prompt and not through the permission. A card that is
// neither a spell the permission opens nor a land the player can play now
// (CR 305.2b, 305.3) is left out, with no permission. o.Keyword is
// MayCastKeywordPlayOrPaid when the permission is not free, and else is
// MayCastKeywordPlayOrFree whether or not it is set; o.Must is not read.
// With no card left to offer, o.Then runs at once.
//
// It answers false, and changes nothing, when no resolution is open or the
// chooser has left the game.
//
// Caller must hold g.mu (write).
func (g *Game) OfferPlayOrCastAmongForEffect(o ResolutionCastOffer) bool {
	if !g.resolutionOpen || !g.playerInGameLocked(o.Chooser) || o.Permission == nil {
		return false
	}
	keyword := MayCastKeywordPlayOrFree
	if o.Keyword == MayCastKeywordPlayOrPaid {
		keyword = o.Keyword
	}
	var offered []uuid.UUID
	for _, id := range o.Cards {
		z := g.findCardZoneLocked(id)
		if z == nil {
			continue
		}
		c, ok := g.cardInZoneLocked(z, id)
		if !ok || (!o.Permission.OffersASpell(c) && !g.canPlayAsLandDuringResolutionLocked(o.Chooser, c)) {
			continue
		}
		perm := *o.Permission
		perm.Player = o.Chooser
		if g.GrantCastPermissionOverCardForEffect(id, perm) {
			offered = append(offered, id)
		}
	}
	if g.queueResolutionCastOfferLocked(resolutionCastOffer{
		Chooser:      o.Chooser,
		Source:       o.Source,
		Reason:       o.Reason,
		Candidates:   offered,
		Keyword:      keyword,
		AcceptLabel:  o.AcceptLabel,
		DeclineLabel: o.DeclineLabel,
		Then:         o.Then,
		Carry:        o.Carry,
	}) == uuid.Nil {
		g.runResolutionCastThenLocked(o.Then.Key(), o.Chooser, o.Source, o.Carry)
	}
	return true
}

// canPlayAsLandDuringResolutionLocked reports whether some face of c is a
// land playerID can play during the open resolution. Caller must hold g.mu.
func (g *Game) canPlayAsLandDuringResolutionLocked(playerID uuid.UUID, c Card) bool {
	for _, face := range c.CastableFaces() {
		if g.CanPlayLandFaceDuringResolutionForEffect(playerID, c.InstanceID, face) {
			return true
		}
	}
	return false
}

// landPlaysAwaitingEntryLocked counts playerID's land plays whose entry is
// paused on a prompt (a shockland's "pay 2 life"). The play is made but the
// turn's tally counts it only as the land enters, so a second land offered
// by the same resolution has to count it here (CR 305.2a). waiting reports
// whether cardID is one of them. Caller must hold g.mu.
func (g *Game) landPlaysAwaitingEntryLocked(playerID, cardID uuid.UUID) (n int, waiting bool) {
	for _, c := range g.PendingChoices {
		if c == nil || c.replacementResume == nil {
			continue
		}
		ev := c.replacementResume.ev
		if ev == nil || !ev.landPlay {
			continue
		}
		waiting = waiting || ev.CardID == cardID
		if ev.landPlayer == playerID {
			n++
		}
	}
	return n, waiting
}

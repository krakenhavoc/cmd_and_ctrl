package game

// permission_face_down_spell.go — a cast permission judges a spell cast
// face down as the object it is (#4452, Assemble the Players).
//
// A face-down spell is a 2/2 creature spell with no name, mana cost or
// types beyond creature (CR 708.4, CR 708.2a), so "a creature spell with
// power 2 or less" admits a 5-power disguise card cast face down (the card's
// ruling). The permission lookups read the card as it sits in its zone,
// whose printed numbers are the real ones, so the lookups that have a claim
// in hand judge this stand-in instead whenever the claim is the card's own
// face-down offer (morph, megamorph, disguise). Only the copy a lookup
// judges is changed; the card in its zone is not.
//
// A spell cast bestowed is judged the same way: it is an Aura enchantment
// spell and not a creature, and only those characteristics decide whether it
// can be cast (CR 702.103b, 702.103d), so "you may cast an Aura spell from
// your graveyard" (Danitha, New Benalia's Light) admits it.

// faceDownSpellStandIn is the card as a face-down or a bestowed cast of it
// would be judged: a copy stamped with the state the offer `claim` names
// gives the spell, or the card unchanged when the claim is neither kind of
// offer of it (or it is already face down).
func faceDownSpellStandIn(card Card, claim string) Card {
	if claim == "" || card.FaceDown {
		return card
	}
	alt := AlternativeCostByKey(castOfferKey(card), AltCostKeyword(claim))
	if alt != nil && alt.Bestow {
		card.Bestowed = true
	}
	if alt == nil || alt.FaceDown == nil {
		return card
	}
	card.SetFaceDown(alt.FaceDown.Kind)
	return card
}

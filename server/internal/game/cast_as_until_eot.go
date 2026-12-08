package game

// cast_as_until_eot.go — S82 GAP10 seam S10-16 (#6479), owner answer Q27:
//
//	Standard Procedure  "{1}, Reveal Standard Procedure from your hand:
//	                     Choose an instant or sorcery card with mana value 3
//	                     or less currently legal in the Standard format.
//	                     Standard Procedure becomes that card until end of
//	                     turn."
//
// The owner's reading: "becomes that card until end of turn" lasts while it
// is cast: it is cast as the chosen card (its mana cost, text and types) and
// stays that card on the stack until end of turn or until it leaves the
// stack. That is the S8-25 cast-as object (cast_as.go) made by an effect
// rather than declared before a cast: the card's own values are kept on
// Card.CastAs and the chosen card's are written onto it, so every gate of
// the cast reads the chosen card. The record is marked UntilEndOfTurn, which
// is all that differs: passing priority does not undo it, it needs no
// permission to be cast, and the turn's cleanup step ends it wherever the
// card still is (hand or stack). Every other move ends it as it ends any
// cast-as object (CR 400.7). Data on the card; no func reachable from Game.

// BecomeCatalogCardUntilEndOfTurnForEffect makes the object `ref` (a card in
// a hand) the catalog card `t` until end of turn. False, with nothing
// changed, when that object is no longer in a hand (CR 400.7: a card that
// moved is a new object the effect does not name).
//
// Caller must hold g.mu (write).
func (g *Game) BecomeCatalogCardUntilEndOfTurnForEffect(ref ObjectRef, t Card) bool {
	card, zone := g.castAsCardLocked(ref.ID)
	if card == nil || zone != ZoneHand || card.ObjectEpoch != ref.Epoch {
		return false
	}
	if card.CastAs != nil {
		card.restoreCastAs()
	}
	own := printedValuesOf(*card)
	card.CastAs = &CastAsRecord{
		Own:            own,
		Source:         ref,
		By:             card.Owner,
		Declared:       true,
		UntilEndOfTurn: true,
	}
	card.setPrintedValues(CopiableValuesOf(t))
	card.ManaAbilities = append([]ManaAbilityShape(nil), t.ManaAbilities...)
	card.ActivatedAbilities = append([]ActivatedAbilityShape(nil), t.ActivatedAbilities...)
	g.layerVersion.Add(1)
	return true
}

// sweepCastAsUntilEndOfTurnLocked ends every "until end of turn" cast-as
// object at the cleanup step (CR 514.2): in a hand, or still on the stack.
//
// Caller must hold g.mu (write).
func (g *Game) sweepCastAsUntilEndOfTurnLocked() {
	zones := g.castAsZonesLocked()
	if g.Stack != nil {
		zones = append(zones, g.Stack)
	}
	changed := false
	for _, z := range zones {
		for i := range z.Cards {
			if c := &z.Cards[i]; c.CastAs != nil && c.CastAs.UntilEndOfTurn {
				c.restoreCastAs()
				changed = true
			}
		}
	}
	if changed {
		g.layerVersion.Add(1)
	}
}

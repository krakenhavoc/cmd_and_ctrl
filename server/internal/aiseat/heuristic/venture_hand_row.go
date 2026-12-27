package heuristic

// venture_hand_row.go is Config.PriceHandVentureRows (#8338): a row
// activated from the hand that discards its own card and ventures into
// the dungeon (Radiant Solar's "{W}, Discard this card: Venture into the
// dungeon and you gain 3 life") is worth the room it would enter, less
// the card it throws away.
//
// An ability activated from the hand has no battlefield source, so the
// generic activation price gave it the flat ActivateBase and charged
// nothing for the card it discards. With two lands on turn 5 the bot
// pitched a 6-mana 3/6 flying lifelinker for +0.50 over passing.
//
// The price is
//
//	venture − discardsCost(card)
//
// the venture at PriceVentures' room (venture_value.go), and the card at
// ADR 0126 §7's price for a card discarded to pay a cost (purpose.go's
// discardsCost, what an activation's discard cost is charged): the
// card's cardValue, less any discard payoff. The row's mana is charged as
// every activation's is. The 3 life is left out: no purpose declares a
// plain life gain.

// handVentureRowValue prices one such activation (see the file comment).
// ok is false for any other activation, or with the switch off.
func (p *Policy) handVentureRowValue(st *state, cp activateParams) (float64, string, bool) {
	if !p.cfg.PriceHandVentureRows || !p.cfg.PriceVentures || st.bf[cp.SourceCardID] != nil {
		return 0, "", false
	}
	card := st.handCard(cp.SourceCardID)
	if card == nil {
		return 0, "", false
	}
	for i := range card.ZoneAbilities {
		row := &card.ZoneAbilities[i]
		if row.Index != cp.AbilityIndex {
			continue
		}
		if !row.DiscardSelf || row.Purpose == nil || row.Purpose.Ventures <= 0 {
			return 0, "", false
		}
		v := p.ventureValue(st, row.Purpose.Ventures) - p.discardsCost(st, card.InstanceID, []string{card.InstanceID})
		return v, "activate from hand (venture, discarding the card)", true
	}
	return 0, "", false
}

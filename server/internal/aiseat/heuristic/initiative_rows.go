package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// initiative_rows.go is Config.PriceInitiativeRows (#8338): a spell or an
// activated row that makes the bot take the initiative (CR 726,
// Purpose.TakesInitiative on the card or on the row) is priced with it,
// as #8332's crownCastValue prices an enters row.
//
// #8332 declared and priced the 18 "When this enters, you take the
// initiative" rows. Four sources took it elsewhere and declared nothing:
// From the Catacombs' and Explore the Underdark's spell text, Dungeoneer's
// Pack's sacrifice row, and Loot Dispute's enters row, which also makes a
// Treasure and so was not built by WhenThisEntersYouTakeTheInitiative.
// Loot Dispute now declares it on its enters row and is priced by
// crownCastValue under PriceInitiativeCasts. The other three declare it
// on the card or the row and are priced here: CrownCards cards while the
// bot doesn't hold the initiative. While it does, taking it again is the
// venture into Undercity it causes (CR 726.5, initiative_retake.go).

// initiativeTakeValue is what taking the initiative is worth to the bot
// now, for a purpose that declares it: zero with the switch off, without
// the declaration, or while the bot holds it.
func (p *Policy) initiativeTakeValue(st *state, pv *protocol.PurposeView) float64 {
	if !p.cfg.PriceInitiativeRows || pv == nil || !pv.TakesInitiative || st.view == nil {
		return 0
	}
	if st.view.Initiative == st.me {
		// #8338 (initiative_retake.go): taken again, it ventures again.
		return p.initiativeRetakeValue(st)
	}
	return p.cfg.CrownCards * st.w.Hand
}

// initiativeSpellValue is a cast's declared initiative, read off the card:
// an instant's or sorcery's spell text. A permanent's enters row is
// crownCastValue's.
func (p *Policy) initiativeSpellValue(st *state, card *protocol.CardView) float64 {
	if card == nil || card.Unimplemented {
		return 0
	}
	return p.initiativeTakeValue(st, card.Purpose)
}

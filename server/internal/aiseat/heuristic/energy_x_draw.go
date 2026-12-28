package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// energy_x_draw.go is Config.EnergyXDrawsToRoom (#8946): an activation that
// pays X energy to draw X cards (Sphinx of the Revelation's "{W}{U}{U},
// {T}, Pay X {E}: Draw X cards.") draws the cards the hand can hold, and
// keeps the rest of the energy.
//
// The enumerator announced the row only at the largest X the energy pays,
// and the row declared no DrawsIsX, so it was a flat +4.22 at any X. In
// data130's seed 13010201 (game 50547f8b, round 9) the creative-energy deck
// had 19 energy and an empty hand: it drew 19 cards, cast two, and
// discarded 10 in its cleanup. With X=8 its second Sphinx, or this one the
// next turn, had 11 energy left to draw with.
//
// The row now declares DrawsIsX, so its price is the room-aware draw
// (draw_value.go): each card up to the hand's room is a card in hand, each
// past it drawOverflowShare of one, less the energy each X spends. Past
// the room a card is worth what its energy costs, so every X from the room
// up prices the same. Two things make the bot take the room:
//
//   - XOffer (xlife_offer.go, aiseat.XOfferer) names the X that fills the
//     hand to its room, so the enumerator offers it beside the largest X
//     (legal's activation_x_offer.go);
//   - energyXDrawWaste charges each card past the room
//     energyXDrawWasteWeight, so of the X values that price the same the
//     smaller wins. It only breaks that tie, as stealXWaste does for a
//     steal's X.

// energyXDrawWasteWeight is what each card an energy X draw makes past
// the hand's room costs the activation: a tie-break, smaller than any
// difference the room-aware draw price makes.
const energyXDrawWasteWeight = 0.01

// energyXDraws reports whether row pays X energy to draw X cards.
func energyXDraws(row *protocol.ActivatedAbilityView) bool {
	return row != nil && row.EnergyCostX && row.Purpose != nil && row.Purpose.DrawsIsX
}

// energyXDrawOffer is the X in lo..hi that fills the bot's hand to its
// room for src's energy X draw, nil when src has none or the switch is
// off.
func (p *Policy) energyXDrawOffer(st *state, src *protocol.CardView, lo, hi int) []int {
	if !p.cfg.EnergyXDrawsToRoom || src == nil || src.Controller != st.me || lo > hi {
		return nil
	}
	for i := range src.ActivatedAbilities {
		if energyXDraws(&src.ActivatedAbilities[i]) {
			room := st.drawRoom(nil)
			x := hi
			if room < float64(hi) {
				x = max(int(room), lo)
			}
			return []int{x}
		}
	}
	return nil
}

// energyXDrawWaste is the charge on activating row at X for the cards it
// draws past the hand's room. Zero for any other row, or with the switch
// off.
func (p *Policy) energyXDrawWaste(st *state, row *protocol.ActivatedAbilityView, x int) float64 {
	if !p.cfg.EnergyXDrawsToRoom || !energyXDraws(row) {
		return 0
	}
	if past := float64(x) - st.drawRoom(nil); past > 0 {
		return energyXDrawWasteWeight * past
	}
	return 0
}

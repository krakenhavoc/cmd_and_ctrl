package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_discard_row.go is Config.PriceHandDiscardRows (#8649): a row
// activated from the hand that discards its own card (cycling, channel,
// Faerie Macabre, Magma Opus, Greater Tanuki) pays for that card.
//
// Such a row has no battlefield source, so the activation price never
// found its row: rowPurpose(nil, …) is nil, the row's declared purpose
// on the hand card's zone_abilities was never read, and the move took the
// flat ActivateBase plus its targets. Nothing was charged for the card:
// only discardsCost charges a discard, and it reads the move's
// discard_ids, which a "Discard this card" cost doesn't send. With Radiant
// Solar in hand and two Plains on turn 5 the bot pitched a 6-mana 3/6
// flying lifelinker for +0.50 over passing.
//
// With the switch on the row is priced
//
//	generic + purpose − discardsCost(card)
//
// generic is the activation's price as before (ActivateBase, its
// targets); purpose is purposeValue of the row's declared purpose when
// this Config prices it, else nothing; and the card is charged at ADR
// 0126 §7's discard price, with selfReplacingDiscard's cycling discount
// (never less than the card the row draws). So cycling's declared draw
// counts a card back and a cycler stays near even, ActivateBase above it
// at best: a dead card cycles, a good one stays. A row that declares a
// venture is left to #8338's PriceHandVentureRows, which prices the room
// (Priced reads no venture). A price that is one of the activation's own
// verdicts ("activate: …", a refusal) is kept as it is.

// handDiscardRowValue prices activation m of a hand card whose row
// discards it (see the file comment). ok is false for any other
// activation, or with the switch off.
func (p *Policy) handDiscardRowValue(st *state, m legal.Move, cp activateParams) (float64, string, bool) {
	if !p.cfg.PriceHandDiscardRows || st.handRowPricing || st.bf[cp.SourceCardID] != nil {
		return 0, "", false
	}
	card := st.handCard(cp.SourceCardID)
	row := handZoneRow(card, cp.AbilityIndex)
	if row == nil || !row.DiscardSelf || row.Purpose != nil && row.Purpose.Ventures > 0 {
		// A row that ventures is #8338's (Radiant Solar's declared
		// venture, PriceHandVentureRows): Priced reads no venture.
		return 0, "", false
	}
	st.handRowPricing = true
	v, why := p.payoffOf(st, m)
	st.handRowPricing = false
	if why != "activate" && !strings.HasPrefix(why, "activate (") {
		return v, why, true
	}
	var ps purposeSet
	// #8753 (cycled_targets.go): tokens for the {X} its trigger pays.
	pv, x := p.paidXTokens(st, p.cycledRowPurpose(row.Purpose), row, cp.XValue)
	ps.add(pv)
	if row.Purpose != nil && p.purposePriced(ps) {
		v += p.purposeValue(st, ps, x, nil, false)
	}
	// #8753: and the trigger its cycling sets off.
	v += p.cycleTriggerValue(st, card, row, cp.XValue)
	v -= p.discardsCost(st, card.InstanceID, []string{card.InstanceID})
	return v, "activate from hand (discarding the card)", true
}

// handZoneRow is hand card c's zone row at index, nil when it has none.
func handZoneRow(c *protocol.CardView, index int) *protocol.ActivatedAbilityView {
	if c == nil {
		return nil
	}
	for i := range c.ZoneAbilities {
		if c.ZoneAbilities[i].Index == index {
			return &c.ZoneAbilities[i]
		}
	}
	return nil
}

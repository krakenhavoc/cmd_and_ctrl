package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_pays_back.go is Config.CounterPaysBack (#7977): a counter that
// pays the countered spell's controller is priced net of the payment.
//
// Three of the curated decks' counters hand the player whose spell they
// counter something: Swan Song a 2/2 flying Bird, Arcane Denial two cards
// at the next upkeep, An Offer You Can't Refuse two Treasures. The
// catalog declares it as the spell target's `returns` (#2679's removal
// gift, which a stack target may now carry), and removalReturnsValue
// read it only for a permanent. So each was priced as a Counterspell:
// bot74's 7400403 turn 11 spent Swan Song on a Lightning Bolt at the
// bot's face at 28 life (+2.40) and gave its caster the Bird, and
// 7400402 turn 14 spent Arcane Denial on Hero's Blade (+3.45), drawing
// an empty-handed boros-voltron two cards.
//
// The payment is priced as that seat would value it: the token at its
// body (CreatureValue of a token of the printed size), a card at Hand,
// a Treasure at half a ManaSource (foodTreasureValue's price for one
// more mana).

// counterPaybackValue is what counter targets `targets` hand the
// controllers of the opponents' spells they counter, for the caller to
// take off the counter's price. Zero with the switch off, and for a
// spell of the bot's (a counter war's own side is not paid to it).
func (p *Policy) counterPaybackValue(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.CounterPaysBack {
		return 0
	}
	var v float64
	for _, t := range targets {
		if t.Kind != "card" {
			continue
		}
		sc := st.stack[t.ID]
		if sc == nil || sc.Controller == st.me {
			continue
		}
		e := entryOf(t)
		if e == nil || e.Returns == nil {
			continue
		}
		v += st.paybackValue(sc.Controller, e.Returns)
	}
	return v
}

// paybackValue is what return r is worth to seat `to`.
func (st *state) paybackValue(to string, r *protocol.TargetReturnView) float64 {
	var v float64
	if r.CreatureTokens > 0 {
		token := protocol.CardView{Power: r.TokenPower, Toughness: r.TokenToughness, IsToken: true, Controller: to}
		v += float64(r.CreatureTokens) * st.w.CreatureValue(&token)
	}
	v += float64(r.Draws) * st.w.Hand
	v += float64(r.Treasures) * st.w.ManaSource / 2
	return v
}

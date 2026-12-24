package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// symmetric_draw_row.go is Config.LeaderSkipsSharedDraws (#7617): far ahead
// of every opponent, an activated row that makes each player draw a fixed
// number of cards is priced for every player it feeds.
//
// #6714 (symmetric_draw.go) prices Folio of Fancies' X. The rows that draw a
// printed number (Temple Bell, Mikokoro) declared only `value`, so each took
// the flat ActivateBase whoever drew. With a board four times the last
// opponent's, the bot tapped Temple Bell and gave that player, who had no
// hand and ten open mana, a card (judged-eb525546-2089-s0). A shared card
// helps the seat that needs an answer, so the bot that is winning is the one
// with the least use for it.
//
// At an even table the row keeps its old price, and #7217
// (activation_wait.go) decides when: a deck built around the Bell still uses
// it, as #7217's own test has it with mana open. The two judged
// windows that accept the tap are at 1.25 times the best opponent's strength
// or less, and the one above is at 4.2 times; the 2 between them is a choice,
// not a measurement.
//
// The row declares the number (Purpose.EachPlayerDraws), and only when the
// draw is its whole effect: Geier Reach Sanitarium's "then discards a card"
// and a parley do not. The price is symmetricDrawValue's: the bot's own
// cards, by the room its hand has, less each opponent's at the opposition
// weights, plus what the bot's own draw punishers take. A draw the bot's
// library or life can't pay for is priced as any draw of its own is.

// sharedDrawLead is how many times the strongest opponent's strength
// (SeatEval.Strength) the bot's must be for it to be far ahead.
const sharedDrawLead = 2.0

// farAhead reports whether the bot's strength is sharedDrawLead times that
// of every live opponent. False with no opponent left.
func (st *state) farAhead() bool {
	me := st.evals[st.me]
	if me == nil {
		return false
	}
	found := false
	for id, e := range st.evals {
		if id == st.me || e == nil || e.Eliminated {
			continue
		}
		if me.Strength < sharedDrawLead*e.Strength {
			return false
		}
		found = true
	}
	return found
}

// eachPlayerDrawsRow prices a row whose whole effect is a symmetric draw of
// a printed number, false for any other, with the switch off, or when the
// bot is not far ahead.
func (p *Policy) eachPlayerDrawsRow(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.LeaderSkipsSharedDraws || src == nil || row == nil ||
		row.Purpose == nil || row.Purpose.EachPlayerDraws <= 0 || !st.farAhead() {
		return 0, false
	}
	n := row.Purpose.EachPlayerDraws
	v := p.symmetricDrawValue(st, purposeSet{eachDrawsX: true}, n, src)
	// The bot's own half may kill it: an opponent's Sheoldred, an empty
	// library.
	if own := p.drawsValue(st, float64(n), src); own < 0 {
		v += own
	}
	return v, true
}

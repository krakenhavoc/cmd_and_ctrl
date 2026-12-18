package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// symmetric_draw.go is Config.PriceSymmetricDraws (#6714): a draw each
// player gets is priced for every player it feeds.
//
// Folio of Fancies' "{X}{X}, {T}: Each player draws X cards" declared
// only `value`, so it took the flat activation price whatever its X and
// whoever drew. In #3615's round 9 the group-hug seat activated it in
// its own upkeep at 6 and 7 life, X=5 and X=8, with Supreme Verdict,
// Propaganda and Ghostly Prison in hand and a hand of 11 to 35 cards
// already: every opponent drew as many cards as it did, and the mana the
// main phase needed was gone (five windows, judged wrong blind).
//
// The row now declares EachPlayerDrawsX. The bot's own X is priced as
// draw_value.go prices a draw, by the room its hand has; with no maximum
// hand size (Folio's own static) the room is what a hand of the default
// size can use, since a 20-card hand casts no more than a full one. Each
// live opponent's X is a gift, priced by giftsValue at the opposition
// weights, as a draw given to a targeted opponent is.

// defaultMaxHandSize is the hand-size cap of CR 402.2.
const defaultMaxHandSize = 7

// symmetricDrawValue is what a declared each-player draw of `x` is worth
// to the bot: its own cards less what the opponents' cards are worth to
// them. Zero for a purpose that declares none, or under the switch off.
func (p *Policy) symmetricDrawValue(st *state, ps purposeSet, x int, self *protocol.CardView) float64 {
	if !ps.eachDrawsX || !p.cfg.PriceSymmetricDraws || x <= 0 {
		return 0
	}
	n := float64(x)
	kept := min(max(st.usableDrawRoom(self), 0), n)
	own := st.w.Hand * (kept + drawOverflowShare*(n-kept))
	gifts := map[string]*giftAmounts{}
	for id, e := range st.evals {
		if id == st.me || e == nil || e.Eliminated {
			continue
		}
		gifts[id] = &giftAmounts{draws: x}
	}
	return own + p.giftsValue(st, gifts, self)
}

// usableDrawRoom is drawRoom, with a hand of no maximum size capped at
// the default: the cards past it are cards the bot cannot cast before
// it draws again.
func (st *state) usableDrawRoom(self *protocol.CardView) float64 {
	if st.seat == nil || st.seat.MaxHandSize >= 0 {
		return st.drawRoom(self)
	}
	held := st.seat.Hand.Count
	if self != nil && st.mine[self.InstanceID] != nil && held > 0 {
		held--
	}
	plays := 2
	if st.myTurn {
		plays = 1
	}
	return float64(defaultMaxHandSize - held + plays)
}

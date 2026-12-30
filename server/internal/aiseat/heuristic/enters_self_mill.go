package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// enters_self_mill.go is #8375's Config.CastMillsKeepLibrary: a permanent
// whose own enters trigger mills the bot's library is not cast when that
// mill would leave the library under the floor #7175's MillsKeepLibrary
// keeps for an optional mill (self_mill.go, selfMillShort).
//
// In #3615's round 11 (data101, seed 10110301, round 14) dsc-death-toll
// cast Deadbridge Chant at a library of 7, at +3.00. "When this
// enchantment enters, mill ten cards" took all seven, and the seat lost to
// its next draw at 18 life. Its Cemetery Tampering mill had been declined
// at libraries of 20 and 9 under the same floor, but the enters row
// declared nothing, so the cast was priced as if the library could spare
// anything. The row now declares Purpose.SelfMills, as do the catalog's
// other fixed self-mills on entering (Necromancer's Assistant, Laboratory
// Brute, Moldgraf Millipede and others).
//
// It reads the same floor, so it is on only with MillsKeepLibrary. A cast
// face down sets off no enters trigger and is left alone. Off
// (BaselineConfig and `heuristic-without:CastMillsKeepLibrary`) the cast is
// priced as before.

// #10208's Config.CastMillsCountX reads an enters mill counted in the
// cast's X. In data173's seed 17305027 (round 22) dsc-miracle-worker's
// granted miracle offered The Master of Keys at X=20 only, with 33 cards
// in library. "When The Master of Keys enters, put X +1/+1 counters on it
// and mill twice X cards" milled 40, and the seat lost to its next draw at
// 23 life. Its row declared no mill, so the cast was priced as if it milled
// nothing. It now declares SelfMillsCounted twice_cast_x, read at the
// move's X against the same floor.

// #8646's Config.PutMillsKeepLibrary reads the same floor for a put. In
// data123's seed 12270302 (round 13) dsc-death-toll's Winter, Cynical
// Opportunist exiled Obscura Storefront, Deadbridge Chant and Walking
// Ballista at its end step with 14 cards in library, and put the Chant onto
// the battlefield. Its enters mill took the library to 4, and the seat lost
// to an empty draw at 39 life the next round. Winter's picks (exile_put.go)
// priced the Chant by what it is on the battlefield and never read the
// mill a cast of it is refused for. The put can't: its options, and the
// exiled cards, show no ability rows. The exile pick still sees the
// graveyard's copy, so with the switch on a set holding such a permanent is
// worth putMillsShortValue there, and the bot exiles another set or
// nothing.

// putMillsShortValue is an exile set holding a permanent whose enters mill
// leaves the library under the floor: below choosing nothing.
const putMillsShortValue = -1.0

// entersSelfMills is the cards c's enters triggers declare they mill from
// its controller's library. A row that triggers on its own entry beside
// another event (own_entry: Blight Titan's "enters or attacks", #8706)
// mills as it enters too. x is the X c is cast with: with
// CastMillsCountX a row's counted "twice_cast_x" mills twice it (#10208,
// The Master of Keys); a put onto the battlefield passes 0.
func (p *Policy) entersSelfMills(c *protocol.CardView, x int) int {
	if c == nil {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && (r.Enters || r.OwnEntry) && r.Purpose != nil {
			n += max(r.Purpose.SelfMills, 0)
			if p.cfg.CastMillsCountX && r.Purpose.SelfMillsCounted == "twice_cast_x" {
				n += 2 * max(x, 0)
			}
		}
	}
	return n
}

// castMillsShort reports whether casting c at X x mills the bot's library
// under the floor through c's own enters triggers, and with
// CastRecurringMillsKeepLibrary its recurring ones (#10127).
func (p *Policy) castMillsShort(st *state, c *protocol.CardView, x int) bool {
	if !p.cfg.CastMillsKeepLibrary {
		return false
	}
	// #10127 (recurring_self_mill.go): with its upkeep and end-step mills.
	n := p.castSelfMills(c, x)
	if n == 0 {
		n = p.ownCastSelfMills(st, c)
	}
	return p.selfMillShort(st, n)
}

// #10201: in data173's seed 17301012 (round 15) dsc-death-toll cast
// Deadbridge Chant from Cemetery Tampering's hideaway exile at a library
// of 9, at +103.00, and lost to its next draw. A card in exile shows the
// seat no ability rows (the view stamps them on the hand, the command
// zone, the stack, the graveyard and the battlefield), and a hideaway card
// is face down there too, so entersSelfMills read 0. The seat's own
// decklist (ADR 0247 §1) says what each of its cards mills as it enters,
// read off the catalog row as its wipes are, and a card of its own that
// shows no rows is read from there.

// ownCastSelfMills is castSelfMills read off the seat's own decklist, for
// a card of the bot's own that the view shows without its rows. 0 when the
// card shows rows (castSelfMills read them), is another seat's, or the
// policy was not told this seat's deck.
func (p *Policy) ownCastSelfMills(st *state, c *protocol.CardView) int {
	if c == nil || len(c.AbilityRows) > 0 || c.Owner != st.me || p.ownNames == nil || p.ownDeckSeat != st.me {
		return 0
	}
	m, ok := p.ownNames.selfMills[c.Name]
	if !ok {
		return 0
	}
	n := m[0]
	if p.cfg.CastRecurringMillsKeepLibrary {
		n += libraryClockTurns * m[1]
	}
	return n
}

// putMillsShort reports whether putting c onto the battlefield mills the
// bot's library under the floor through c's own enters triggers (#8646).
// c is the graveyard's copy, which shows its rows; nil is never short.
func (p *Policy) putMillsShort(st *state, c *protocol.CardView) bool {
	return p.cfg.PutMillsKeepLibrary && p.selfMillShort(st, p.entersSelfMills(c, 0))
}

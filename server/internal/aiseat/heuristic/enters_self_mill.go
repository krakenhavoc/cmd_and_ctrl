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
// mills as it enters too.
func entersSelfMills(c *protocol.CardView) int {
	if c == nil {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && (r.Enters || r.OwnEntry) && r.Purpose != nil {
			n += max(r.Purpose.SelfMills, 0)
		}
	}
	return n
}

// castMillsShort reports whether casting c mills the bot's library under
// the floor through c's own enters triggers, and with
// CastRecurringMillsKeepLibrary its recurring ones (#10127).
func (p *Policy) castMillsShort(st *state, c *protocol.CardView) bool {
	// #10127 (recurring_self_mill.go): with its upkeep and end-step mills.
	return p.cfg.CastMillsKeepLibrary && p.selfMillShort(st, p.castSelfMills(c))
}

// putMillsShort reports whether putting c onto the battlefield mills the
// bot's library under the floor through c's own enters triggers (#8646).
// c is the graveyard's copy, which shows its rows; nil is never short.
func (p *Policy) putMillsShort(st *state, c *protocol.CardView) bool {
	return p.cfg.PutMillsKeepLibrary && p.selfMillShort(st, entersSelfMills(c))
}

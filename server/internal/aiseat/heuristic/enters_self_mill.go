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

// entersSelfMills is the cards c's enters triggers declare they mill from
// its controller's library.
func entersSelfMills(c *protocol.CardView) int {
	if c == nil {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Enters && r.Purpose != nil {
			n += max(r.Purpose.SelfMills, 0)
		}
	}
	return n
}

// castMillsShort reports whether casting c mills the bot's library under
// the floor through c's own enters triggers.
func (p *Policy) castMillsShort(st *state, c *protocol.CardView) bool {
	return p.cfg.CastMillsKeepLibrary && p.selfMillShort(st, entersSelfMills(c))
}

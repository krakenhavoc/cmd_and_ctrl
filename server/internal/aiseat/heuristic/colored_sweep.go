package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// colored_sweep.go is Config.PriceColoredSweeps (#7789, judged55).
//
// Ugin, the Spirit Dragon's −X exiles each permanent that's one or more
// colors with mana value X or less. It declared nothing, so every X was
// priced at the flat activate, which grows with X, and the bot took the
// largest: seed 7855502, round 13, X=9 (+2.30) exiled its own Atraxa,
// Liliana, Dreadhorde General, Liliana, Death's Majesty and Tyvar for a
// smaller opposing board. The −X now declares a sweep of the
// colored_mana_value_x_or_less class, and sweepShare reads it with the X
// the move names, so each X is priced by what it takes from whom.
//
// X=0 is priced so too (#6665): it exiles every colored token, whose mana
// value is 0, where any other row's X=0 does nothing. And what an
// opponent's −X on the stack takes from the bot (sweepRemoves) is read by
// the same class.

// coloredXSweep is game.SweepColoredManaValueXOrLess on the wire.
const coloredXSweep = "colored_mana_value_x_or_less"

// coloredUpToX reports whether permanent c is in the class at X = x: one
// or more colors, and mana value x or less (a token's is 0).
func coloredUpToX(c *protocol.CardView, x int) bool {
	return len(c.Colors) > 0 && manaValue(c.ManaCost, 0) <= x
}

// sweepsAtZeroX reports whether a row's sweep takes something at X=0: the
// colored permanents with mana value 0.
func sweepsAtZeroX(pv *protocol.PurposeView) bool {
	return pv != nil && pv.Sweep != nil && pv.Sweep.Matches == coloredXSweep
}

// dropColoredSweeps is the class unread, as before #7789: the sweeps
// less those of colored_mana_value_x_or_less.
func dropColoredSweeps(sweeps []protocol.SweepView) []protocol.SweepView {
	var out []protocol.SweepView
	for _, s := range sweeps {
		if s.Matches != coloredXSweep {
			out = append(out, s)
		}
	}
	return out
}

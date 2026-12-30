package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// recurring_self_mill.go is #10127's Config.CastRecurringMillsKeepLibrary
// (data166, table T3, dsc-death-toll).
//
// The library clock (library_clock.go, #6790) and #8375's enters floor
// (enters_self_mill.go) read declared, one-time mills. A permanent whose
// trigger mills its controller every turn was cast as if the library
// could spare anything: Demonic Covenant ("at the beginning of your end
// step, create a 5/5 black Demon creature token with flying, then mill
// two cards") at a library of 12 (seed 16603008, turn 10, +15.60) and of
// 7 (16603012, turn 16, +17.06). The seat drew from an empty library the
// next turn at 21 and at 74 life.
//
// The Covenant's end-step row now declares Purpose.SelfMills 2 beside its
// Fires. With the switch on, a cast counts such a row's mill once for each
// of the libraryClockTurns turns the floor keeps: the library must hold
// the enters mill, those firings and the floor besides, or the cast is
// declined as #8375's is. The first firing comes this turn. A draw a
// recurring trigger gives (the Covenant's Demon attacks) is not declared,
// and is not read. Off (BaselineConfig and
// `heuristic-without:CastRecurringMillsKeepLibrary`) only the enters mill
// counts.

// recurringSelfMills is the cards c's triggers that fire once in each of
// its controller's turns (its upkeep or end step) declare they mill from
// its controller's library.
func recurringSelfMills(c *protocol.CardView) int {
	if c == nil {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Enters || r.Purpose == nil {
			continue
		}
		switch r.Purpose.Fires {
		case "your_end_step", "your_upkeep":
			n += max(r.Purpose.SelfMills, 0)
		}
	}
	return n
}

// castSelfMills is the cards a cast of c is held to mill from the bot's
// library against the floor: its enters mills, and with the switch on its
// recurring mills over the turns the floor keeps. x is the cast's X.
func (p *Policy) castSelfMills(c *protocol.CardView, x int) int {
	n := p.entersSelfMills(c, x)
	if p.cfg.CastRecurringMillsKeepLibrary {
		n += libraryClockTurns * recurringSelfMills(c)
	}
	return n
}

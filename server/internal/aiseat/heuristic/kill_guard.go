package heuristic

// kill_guard.go — #6770: a counterspell guards a kill already set up
// (Config.CounterGuardsKill).
//
// HoldUpMana holds a counterspell at holdCounterShare of CounterValue,
// at the chance an opponent casts a spell worth countering before the
// bot's next turn (one minus holdCounterMiss for each opponent with
// cards). Against one opponent that is 0.3 of 1.25, and any development
// outbids it. In judged-9685ef5d-1999-s2 the bot was at 100 life against
// one seat on 7 with a Consecrated Sphinx; its creatures alone swing for
// 8 past the Sphinx next turn, and it tapped the Swan Song mana for
// Courser of Kruphix. The only thing between the bot and the win was the
// opponent's next spell, and the judge kept Swan Song up.
//
// With the switch on, while next turn's swing (nextSwing) already kills
// every opponent left on one of its tracks (killTracks: life, poison or
// commander damage), each counterspell in hand is held at
// Config.KillGuardValue, at the chance an opponent facing its death
// casts an answer: one minus killGuardMiss for each live opponent with a
// card in hand. The value is the kill a resolved wipe, fog or blocker
// would put off, not a card's worth of development.
//
// Only when every live opponent dies to the swing, each to the whole of
// it: with two or more opponents that overstates the swing (it is
// shared), so the guard holds only when one opponent is left. A board
// that kills nobody next turn holds its counters as before.

// killGuardMiss is the chance that one opponent facing a kill next turn,
// with a card in hand, casts nothing worth countering before then.
const killGuardMiss = 0.3

// killGuard is a counterspell's hold value and chance while the bot's
// kill is set up for its next turn, and false when it is not.
func (p *Policy) killGuard(st *state) (float64, float64, bool) {
	if !p.cfg.CounterGuardsKill || p.cfg.KillGuardValue <= 0 || !st.killSetUp() {
		return 0, 0, false
	}
	miss := 1.0
	for _, o := range st.opps {
		if o.Hand > 0 {
			miss *= killGuardMiss
		}
	}
	if miss >= 1 {
		return 0, 0, false
	}
	return p.cfg.KillGuardValue, 1 - miss, true
}

// killSetUp reports whether the bot's creatures, as they can attack on
// its next turn, kill the one opponent left on some track.
func (st *state) killSetUp() bool {
	var live []*SeatEval
	for _, o := range st.opps {
		if o != nil && !o.Eliminated {
			live = append(live, o)
		}
	}
	if len(live) != 1 {
		return false
	}
	def := live[0]
	seat := st.seatByID(def.ID)
	if seat == nil {
		return false
	}
	for _, tr := range st.killTracks(def, seat) {
		if tr.left > 0 && tr.reach >= tr.left {
			return true
		}
	}
	return false
}

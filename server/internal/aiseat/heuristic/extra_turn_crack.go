package heuristic

// extra_turn_crack.go is Config.ExtraTurnSkipsCrackBack (#8283): on the
// bot's own turn, with its own turn next, no opponent swings before it
// untaps.
//
// The crack-back (#6608, crack_back.go) is every opponent's swing "until
// the bot untaps". With an extra turn queued for the bot (Temporal
// Manipulation, Time Stretch's second turn, Capture of Jingzhou), or after
// every other seat's next turn is skipped, the next turn is the bot's own
// (TurnView.NextSeat, ADR 0188 Decision 9), and its creatures untap in that
// turn's untap step before any opponent can declare an attack. So the read
// is empty: keepValue charges an attacker nothing and the flat reserve
// keeps nobody home. In crack_back_test.go's board (judged-703686f5-1213-s3
// cut down) the bot kept its two fliers home before its extra turn.
//
// A replacement skip of the bot's extra turn (Trouble in Pairs, Ugin's
// Nexus) is decided as the turn would begin, so NextSeat cannot see it;
// the bot reads the turn as it is queued.

// ownTurnNext reports whether this is the bot's own turn and the next turn
// is its own too.
func (p *Policy) ownTurnNext(st *state) bool {
	if !p.cfg.ExtraTurnSkipsCrackBack || !st.myTurn || st.view == nil {
		return false
	}
	i := nextTurnSeat(st.view)
	return i >= 0 && st.view.Seats[i].ID == st.me
}

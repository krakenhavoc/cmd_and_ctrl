package heuristic

// shared_turn_next.go is Config.SharedTurnNext (#9576): at a Two-Headed
// Giant table the bot's next turn is its team's (CR 805.4).
//
// The wire names one seat of a team as the next to play, its primary seat.
// Five reads compared that seat, or each seat walked to from it, with the
// bot alone. So for the second player of a team they never saw the bot's
// own turn coming, and a walk "until the bot" passed its teammate and
// counted it as one more opponent:
//
//   - seatsBeforeUntap (block_chump_before_untap.go) had the teammate swing
//     at the bot before it untapped. In seed 9510000's second game the bot
//     chumped a 5/5 with Zulaport Cutthroat for that, at 22 life with 13
//     coming in and its team's turn next.
//   - ownNextSweep (block_own_sweep.go), tapIsFree (free_activation.go) and
//     ownTurnNext (extra_turn_crack.go) read "someone else's turn is next".
//   - forcedAttackAhead (forced_attack_hold.go) kept mana to force the
//     teammate's attack, which the row does not touch.
//
// With the switch on each of them reads the team's turn as the bot's. It
// changes nothing at a table where no turns are shared (shareTeam).

// oursIsTurnOf reports whether seat id's turn is the bot's too: its own, or
// one it shares with a teammate.
func (st *state) oursIsTurnOf(id string) bool {
	return id == st.me || (st.sharedNext && st.shareTeam(id, st.me))
}

// turnAfter is nextTurnSeat, past the active player's teammates when the
// view names no next seat: they are taking the turn that is being played.
func (st *state) turnAfter() int {
	next := nextTurnSeat(st.view)
	t := &st.view.Turn
	if !st.sharedNext || next < 0 || t.NextSeat != nil || len(t.ExtraTurns) > 0 {
		return next
	}
	seats := st.view.Seats
	for k := range len(seats) {
		s := &seats[(next+k)%len(seats)]
		if !s.Eliminated && !st.shareTeam(s.ID, seats[t.ActiveSeat].ID) {
			return (next + k) % len(seats)
		}
	}
	return next
}

// ourTurnNext reports whether the turn after this one is the bot's.
func (st *state) ourTurnNext() bool {
	i := st.turnAfter()
	return i >= 0 && st.oursIsTurnOf(st.view.Seats[i].ID)
}

package heuristic

import "math"

// library_next_turn.go is Config.DrawsKeepNextTurn (#7174): a draw the
// bot chooses that leaves its library unable to cover the next turn of
// the table's clock is priced as the loss it is.
//
// libraryDraws (library_clock.go) refuses a draw past the last card and
// prices the cards dug under the clock's floor at nothing. Nothing,
// though, is not a cost: a draw spell still worth its cast for its other
// half, or for a plan it opens, was cast into a library the next draw
// step empties. In #3615's closeout2 lead audit (seed 152706) esper-control
// at 55+ life on a group-hug table, its library losing three or more
// cards a turn to Howling Mine, Rhystic Study and its own loots, cast
// Ambition's Cost at 13 cards, Divination at 10 and Treasure Cruise at 4.
// One card was left, and it decked at its next draw step against an
// opponent on 3–20 life.
//
// The audit found a second way in. A draw past the last card was already
// priced as the loss it is (suicideValue), but resolvedValueFor then
// lifted the untargeted spell to SpellFloor, "a card that replaces
// itself", and the turn plan cast Treasure Cruise for 3 at a 2-card
// library beside Feed the Swarm (+0.10 + 5.27).
//
// With the switch, a draw that leaves fewer cards in the library than
// the next turn's clock (its cards a turn, rounded up, and at least one)
// is refused like a draw past the last card, and a spell whose draw is
// refused stays refused: SpellFloor does not lift it. The clock counts
// the table's draws and the bot's own, so on a table that draws for
// everyone it asks for several cards: the draw that spends them buys a
// card now with the turn the bot needed to win. Off (BaselineConfig and
// the arena's `heuristic-drawspastnextturn`) the draw is priced as
// before.
//
// #10285: an opponent's hand-counted mill (Folio of Fancies' "each
// opponent mills cards equal to the number of cards in their hand") takes
// the bot's hand from its library on that opponent's turn, so every card
// a draw adds to the hand is one more card the mill takes. In data182's
// seed 18210008 (turn 41) simic-ramp cast Pull from Tomorrow for X=20 at a
// library of 32 under group-hug's Folio, which also lifts the hand cap:
// it kept 26 cards, the Folio milled the 12 left, and it decked at 55
// life. With an opposing live permanent that declares such a mill, the
// next turn's cards also count the bot's hand after the draw (capped at
// its maximum hand size, if it has one).

// nextTurnCards is how many cards the bot's library loses before its
// next chance to act on its own turn: the library clock, rounded up.
func (p *Policy) nextTurnCards(st *state) float64 {
	return max(math.Ceil(p.libraryClock(st)), 1)
}

// drawLeavesNoTurn reports whether drawing n cards from a library of lib
// leaves fewer cards than the next turn's clock.
func (p *Policy) drawLeavesNoTurn(st *state, lib, n float64) bool {
	if !p.cfg.DrawsKeepNextTurn || n <= 0 {
		return false
	}
	return lib-n < p.nextTurnCards(st)+st.handMillAfterDraw(n)
}

// handMillAfterDraw is how many cards a live opponent's hand-counted mill
// takes from the bot's library after it draws n: its hand then, at most
// its maximum hand size. Zero when no opponent controls such a mill.
func (st *state) handMillAfterDraw(n float64) float64 {
	if st.view == nil || st.seat == nil || !st.opponentHandMill() {
		return 0
	}
	h := float64(st.seat.Hand.Count) + n
	if m := st.seat.MaxHandSize; m >= 0 && h > float64(m) {
		h = float64(m)
	}
	return h
}

// opponentHandMill reports whether a live opponent controls a permanent
// with an activated ability that mills each opponent by the cards in
// their hand.
func (st *state) opponentHandMill() bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !st.isOpponent(c.Controller) {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "activated" && r.Purpose != nil && r.Purpose.EachOpponentMillsCounted == "cards_in_their_hand" {
				return true
			}
		}
	}
	return false
}

// refusedDraw reports whether a spell's priced value v is a draw refused
// as a lost game (suicideValue, give or take what else it does), which
// the spell floor must not lift.
func (p *Policy) refusedDraw(v float64) bool {
	return p.cfg.DrawsKeepNextTurn && v <= suicideValue/2
}

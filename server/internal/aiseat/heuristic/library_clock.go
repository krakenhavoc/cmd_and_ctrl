package heuristic

// library_clock.go is Config.PriceLibraryClock (#6790): a draw the bot
// chooses is priced against the cards left in its library, measured by
// how fast the table is emptying it.
//
// In #3615's round 11 the bot decked itself in eight lost games on the
// wide tables, ahead on life in most of them. The group-hug seat's
// Howling Mine, Rites of Flourishing, Temple Bell and Folio of Fancies
// draw for everyone, so a library on table E runs out by turn 12 to 16,
// and the bot kept drawing, dredging and exiling as if it had sixty
// cards: Lord Windgrace's +2 with no card left (En-9042, seq 3565,
// judged wrong blind), Tezzeret's Gambit at 0 cards, Life from the Loam
// dredged from 26 cards to 4 in a turn.
//
// Two rules, both on the bot's own declared draws (drawsValue) and its
// library floors:
//
//   - A draw of more cards than the library holds is refused: the bot
//     loses the next time state-based actions are checked (CR 704.5b).
//   - The library clock is how many cards the bot's library lost per
//     turn of its own over its last few turns (libraryClockWindow), the
//     table's draws, mills and the bot's own choices alike; with no
//     history it is one card a turn. A floor of libraryClockTurns turns
//     of that clock is kept: a drawn card that digs under the floor is
//     worth nothing, and the floors of a dredge, a mill cost and an
//     exile-the-top cost rise to it from DredgeLibraryFloor.
//
// Off (the baseline and the arena's `heuristic-nolibraryclock`) the
// draws are priced as before.

// libraryClockWindow is how many of the bot's own turns the clock reads.
const libraryClockWindow = 3

// libraryClockTurns is how many turns of the clock the floor keeps in
// the library.
const libraryClockTurns = 2

// libraryMark is the bot's library count when one of its turns was seen.
type libraryMark struct {
	turn, count int
}

// noteLibrary records the bot's library at the first decision of each
// of its turns, keeping the last libraryClockWindow. Called with p.mu
// held.
func (p *Policy) noteLibrary(st *state) {
	if !p.cfg.PriceLibraryClock || st.seat == nil || st.view == nil || !st.myTurn {
		return
	}
	n, game := st.view.Turn.Number, st.view.ID+"/"+st.me
	if game != p.libGame {
		// Another game or seat on a reused policy.
		p.libGame, p.libMarks = game, nil
	}
	if k := len(p.libMarks); k > 0 && p.libMarks[k-1].turn >= n {
		if p.libMarks[k-1].turn > n {
			p.libMarks = nil
		} else {
			return
		}
	}
	p.libMarks = append(p.libMarks, libraryMark{turn: n, count: st.seat.Library.Count})
	if len(p.libMarks) > libraryClockWindow {
		p.libMarks = p.libMarks[len(p.libMarks)-libraryClockWindow:]
	}
}

// libraryClock is the cards the bot's library loses per turn of its own,
// at least one (its draw step).
func (p *Policy) libraryClock(st *state) float64 {
	marks := p.libMarks
	if len(marks) < 2 || st.seat == nil || st.view == nil || p.libGame != st.view.ID+"/"+st.me {
		return 1
	}
	first, last := marks[0], marks[len(marks)-1]
	lost := float64(first.count - min(last.count, st.seat.Library.Count))
	return max(lost/float64(len(marks)-1), 1)
}

// libraryFloor is the fewest cards the bot keeps in its library under
// the clock: libraryClockTurns turns of it.
func (p *Policy) libraryFloor(st *state) int {
	return int(libraryClockTurns*p.libraryClock(st) + 0.5)
}

// libraryFloorOr is `floor`, raised to the clock's floor under
// PriceLibraryClock.
func (p *Policy) libraryFloorOr(st *state, floor int) int {
	if !p.cfg.PriceLibraryClock {
		return floor
	}
	return max(floor, p.libraryFloor(st))
}

// libraryDraws is how many of `n` drawn cards are worth a card under the
// clock, and whether the draw empties the library past its last card.
func (p *Policy) libraryDraws(st *state, n float64) (kept float64, decks bool) {
	if !p.cfg.PriceLibraryClock || st.seat == nil || st.seat.Library.Kind != "library" {
		return n, false
	}
	// #10226 (own_cast_draws.go): less what the bot's own stack items
	// still draw it.
	lib := st.ownLibraryLeft(p.cfg)
	if n > lib {
		return 0, true
	}
	if p.drawLeavesNoTurn(st, lib, n) {
		return 0, true
	}
	under := n - max(lib-float64(p.libraryFloor(st)), 0)
	return n - min(max(under, 0), n), false
}

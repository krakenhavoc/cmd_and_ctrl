package heuristic

// library_floor_lands.go is Config.LibraryFloorGatesLands (#8237): a land
// the bot puts onto the battlefield that takes its library under the
// library clock's floor (library_clock.go: two turns of the table's clock)
// is not taken, as a mill, a dredge or an exile-the-top cost under that
// floor already is not.
//
// In #3615's round 11 (data92, seed 9292602, a Planechase table) Zimone,
// Mystery Unraveler's deck lost to an empty library at 41 life, the
// highest total at the table. Its library ran 92 → 0 in twelve turns, 6
// to 13 cards a turn from round 8. Two of the ways out reached the clock
// only when they emptied the library (landfall_library.go):
//
//   - Titania's Forest replayed from the graveyard each turn, whose
//     landfall set off Zimone's manifest dread: two cards a land, one to
//     the battlefield face down and one to the graveyard. Zimone's row now
//     declares them (LandfallPayoff.Mills 2).
//   - Kodama's Reach at a library of 8, with the clock near eight a turn:
//     two basics searched out.
//
// With the switch, a land drop whose declared landfall draws and mills,
// and a search whose lands, tutors and landfall take the library from at
// or above the floor to under it, are declined (millCostDeclined). One
// already under the floor is declined too while it takes any card: the
// next draws are what the library is for. A land drop with no landfall
// row that takes from the library takes nothing, and is played as before;
// so is everything before the clock has two of the bot's turns to read.
//
// Ugin, the Ineffable's +1 ("exile the top card") declares the card as
// SelfMills, which Config.MillsKeepLibrary already holds to the same
// floor (self_mill.go).
//
// Off (BaselineConfig and `heuristic-without:LibraryFloorGatesLands`)
// only a land that empties the library is refused.

// libraryFloorTaken reports whether taking n cards from the bot's own
// library leaves it under the clock's floor. Only once the clock has read
// the library at two of the bot's turns (as horizonOn waits): with no
// history the floor is the one-card default's two cards, and a land that
// empties the library is already refused (landfall_library.go).
func (p *Policy) libraryFloorTaken(st *state, n int) bool {
	if !p.cfg.LibraryFloorGatesLands || !p.cfg.PriceLibraryClock || n <= 0 ||
		st.seat == nil || st.seat.Library.Kind != "library" || st.view == nil ||
		len(p.libMarks) < 2 || p.libGame != st.view.ID+"/"+st.me {
		return false
	}
	return st.seat.Library.Count-n < p.libraryFloor(st)
}

// landfallFloorLoss is the cards one land entering takes from the
// library through the bot's declared landfall rows, less a card exiled
// that it may play (Valakut Exploration's, kept as a drawn card is under
// Config.HorizonKeepsPlayableExile, #7367).
func (st *state) landfallFloorLoss(cfg Config) int {
	_, _, playable := st.landfallLibrary(cfg)
	return max(st.landfallLibraryLoss(cfg)-playable, 0)
}

// landDropUnderFloor reports whether one land entering under the bot's
// control takes its library under the floor through its own declared
// landfall rows.
func (p *Policy) landDropUnderFloor(st *state) bool {
	return p.libraryFloorTaken(st, st.landfallFloorLoss(p.cfg))
}

// searchUnderFloor reports whether a purpose that puts lands onto the
// battlefield takes the library under the floor: its lands (read as
// searched from the library, as searchDecks reads them), tutored cards
// and landfall draws and mills.
func (p *Policy) searchUnderFloor(st *state, ps purposeSet) bool {
	if ps.lands <= 0 {
		return false
	}
	_, _, playable := st.landfallLibrary(p.cfg)
	return p.libraryFloorTaken(st, st.searchLibraryLoss(p.cfg, ps)-ps.lands*playable)
}

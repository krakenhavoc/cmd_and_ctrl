package heuristic

// landfall_library.go is #6696's Config.LandfallKeepsLibrary: a land
// drop whose landfall rows would empty the bot's library is not made.
//
// In #3615's round 9 (`judged-9685ef5d-1999-s2`) the bot had two cards
// in its library, Tatyova, Benthic Druid (landfall: draw a card) and
// Icetill Explorer (landfall: mill a card). It played Reflecting Pool
// from its graveyard, priced at the flat LandValue: the draw and the
// mill took the last two cards, and its next draw would lose it the game
// (CR 704.5b). The library clock (library_clock.go) prices the draws the
// bot chooses, not the ones a land sets off.
//
// With the switch, a land drop whose declared landfall draws and mills
// (each row's `landfall_payoff`, times the triggers per land) reach the
// cards left in the library is priced as a loss. Off (BaselineConfig and
// the arena's `heuristic-landfalldecks`) the drop keeps its price.

// landfallLibraryLoss is the cards the bot's library loses to its own
// declared landfall rows for one land entering: draws and mills, times
// the triggers each land causes (landfallTriggers).
func (st *state) landfallLibraryLoss(cfg Config) int {
	if st.view == nil {
		return 0
	}
	n := 0
	cards := st.view.Battlefield.Cards
	for i := range cards {
		c := &cards[i]
		if c.Controller != st.me {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && landfallRowRead(cfg, r.Purpose.LandfallPayoff) {
				n += max(r.Purpose.LandfallPayoff.Draws, 0) + max(r.Purpose.LandfallPayoff.Mills, 0)
			}
		}
	}
	return n * st.landfallTriggers(cfg)
}

// landDropDecks reports whether one land entering under the bot's
// control empties its library through its landfall rows, so that its
// next draw loses it the game.
func (p *Policy) landDropDecks(st *state) bool {
	if !p.cfg.LandfallKeepsLibrary || st.seat == nil || st.seat.Library.Kind != "library" {
		return false
	}
	loss := st.landfallLibraryLoss(p.cfg)
	return loss > 0 && loss >= st.seat.Library.Count
}

// searchDecks reports whether a declared purpose that puts lands onto
// the battlefield (Config.SearchKeepsLibrary) empties the bot's library
// before its next draw: the lands and tutored cards it takes, plus its
// own declared landfall draws and mills for each land. Lands is read as
// searched from the library unless the row says it comes from the hand
// (LandsFromHand): at a library of a few cards that errs on the
// side of keeping the library. A search that finds nothing takes
// nothing, so this reads the worst case, which is the one that loses.
func (p *Policy) searchDecks(st *state, ps purposeSet) bool {
	if !p.cfg.SearchKeepsLibrary || ps.lands <= 0 || st.seat == nil || st.seat.Library.Kind != "library" {
		return false
	}
	return st.searchLibraryLoss(p.cfg, ps) >= st.seat.Library.Count
}

// searchLibraryLoss is the cards a purpose that puts lands onto the
// battlefield takes from the bot's library: the lands and tutored cards
// it takes, plus its own declared landfall draws and mills for each land.
func (st *state) searchLibraryLoss(cfg Config, ps purposeSet) int {
	// #7081: a land put from the hand takes none of the library itself.
	return ps.lands*(1+st.landfallLibraryLoss(cfg)) - min(ps.landsFromHand, ps.lands) + max(ps.tutors, 0) + max(ps.selfMill, 0)
}

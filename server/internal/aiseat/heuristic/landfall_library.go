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
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.LandfallPayoff != nil {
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

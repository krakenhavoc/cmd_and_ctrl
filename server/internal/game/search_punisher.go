package game

// PaysOnOpponentSearch reports whether c, a card in any zone, is a
// permanent that pays out when an opponent searches their library (#8236):
// a triggered row declaring Fires opponent_search (Wan Shi Tong,
// Librarian; Archivist of Oghma), or the printed "You control your
// opponents while they're searching their libraries" (Opposition Agent,
// Spec.ControlsOpponentsSearches). Cast while an opponent's search is on
// the stack, such a permanent resolves first and is on the battlefield
// for the search (CR 405.5, 608.1). Smart auto-pass reads it off a cast
// in hand; the bot's Config.FlashBeforeSearch (#6696) makes the same play.
func PaysOnOpponentSearch(c *Card) bool {
	if c == nil {
		return false
	}
	if controlsSearches(c) {
		return true
	}
	for _, t := range triggersOf(c) {
		if t.Purpose.Fires == FiresOpponentSearch {
			return true
		}
	}
	return false
}

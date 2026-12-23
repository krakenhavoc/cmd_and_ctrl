package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// search_entry_board.go: a searched land's entry read off the board
// (#7266, Config.SearchEntryByBoard).
//
// searchEntryValue charged the tapped gap only for a land whose own
// land_entry is "tapped". A battle land, a check land, a slow land and a
// fast land carry an empty land_entry and a condition instead, which
// landEntry already resolves for the land drop. The search never asked
// it, so once #7184 charged a shockland for its life, Three Visits with
// Drowned Catacomb and Overgrown Tomb out and no basic took Canopy Vista,
// which enters tapped, over Temple Garden (data27, 3-seat 56209 A).

// searchedLandEntry is the entry searchEntryValue reads: landEntry with
// Config.SearchEntryByBoard on (a conditional land resolved against the
// board), the land's own land_entry otherwise.
func (p *Policy) searchedLandEntry(st *state, c *protocol.CardView) string {
	if p.cfg.SearchEntryByBoard {
		return p.landEntry(st, c)
	}
	if c.Purpose == nil {
		return ""
	}
	return c.Purpose.LandEntry
}

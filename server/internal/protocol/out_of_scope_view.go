package protocol

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// outOfScopeNote is CardView.OutOfScope: what a player is told about a
// card C2 has decided not to play (#8353), "" for any other card and for
// a face-down one (CR 708.2).
func outOfScopeNote(c *game.Card) string {
	if c.FaceDown {
		return ""
	}
	card, _ := game.OutOfScope(c.OracleID)
	return card.Note
}

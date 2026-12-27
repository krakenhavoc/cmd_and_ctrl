package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// range_information.go: CR 801.11 for a count over the board (ADR 0250
// §3, #9148). "If a spell or ability requires information from the game,
// it gets only information from within its controller's range of
// influence. It doesn't see objects or events outside its controller's
// range of influence."
//
// A card that counts permanents of any controller ("for each Goblin on
// the battlefield") counts through CountSeenOnBattlefield with the
// controller of the counting spell or ability as the viewer. A count of
// what the controller controls needs nothing more: their own permanents
// are always within their range (CR 801.2b). The rows move over card by
// card; the ADR lists the ones that have.

// CountSeenOnBattlefield counts the battlefield permanents, of any
// controller, that pass pred and that a spell or ability `viewer`
// controls sees (game.SeesForEffect). Read through the layered view. A
// table without a limited range sees them all, and so does a viewer of
// uuid.Nil.
//
// Caller must be inside the resolution frame or a layer pass (holds g.mu).
func CountSeenOnBattlefield(g *game.Game, viewer uuid.UUID, pred func(game.Card) bool) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if pred(c) && g.SeesForEffect(viewer, &c) {
			n++
		}
	}
	return n
}

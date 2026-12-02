package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d106_helpers.go — shapes the Kamigawa batch d106 shares (S82 #5603).

// ZuberaThatDiedThisTurn counts the Zubera that died this turn, any
// controller, tokens included: the creature-to-graveyard moves of the
// turn's log whose permanent was a Zubera as it last existed on the
// battlefield (CR 603.10a). A dying Zubera counts itself, since its own
// move is in the log by the time its trigger resolves; Ashen-Skin,
// Dripping-Tongue and Ember-Fist Zubera read it as they resolve.
//
// "Zubera" is a word of the source's text (CR 612.2), read through the item's
// text reader.
func ZuberaThatDiedThisTurn(g *game.Game, item *game.StackItem) int {
	word := g.TextReaderForEffect(item).TextSubtype("Zubera")
	n := 0
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard {
			continue
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if !ok || !LeftAsType(ev, c, "creature") || !LeftAsSubtype(ev, c, word) {
			continue
		}
		n++
	}
	return n
}

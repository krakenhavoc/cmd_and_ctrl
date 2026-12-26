package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_tapped_rock.go is Config.PlanSkipsTappedRockMana (#8510): a turn
// plan (ADR 0136) counts no mana this turn from a permanent spell that
// enters tapped.
//
// castAddsMana adds a rock's mana ability to the turn's sources once the
// rock resolves, since a rock has no summoning sickness (CR 302.6). A
// rock that enters tapped can't be tapped for mana until it untaps, so
// it adds nothing this turn. Worn Powerstone's view says so in the row
// effects.SelfEntersTapped labels ("Enters tapped."), and nothing read
// it: in data112's seed 11201102 the bot, with three Swamps and Cabal
// Coffers, chose "Worn Powerstone → Burnished Hart (+4.57)", cast the
// Powerstone tapped, and Hart was never offered again that turn.
//
// The row's label is the signal, as cash_draw_land.go reads a land's: a
// static row whose label starts "Enters tapped" (the label
// SelfEntersTappedWithCounters writes starts the same way). A rock that
// enters tapped only sometimes declares no such unconditional row, and
// is read as before. Next turn's mana is not this file's: a two-turn
// model that counts the rock untapped next turn is unchanged.

// entersTappedPermanent reports that the nonland permanent card c says it
// always enters tapped.
func entersTappedPermanent(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "static" && strings.HasPrefix(r.Label, "Enters tapped") {
			return true
		}
	}
	return false
}

package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exchange_row.go (data190) widens own_removal_row.go's rule
// (Config.RemovalRowsHarmOwn, #7274) to an activated row that exchanges
// control of a permanent of the bot's own for an opponent's, when the row
// declares no purpose for that pick.
//
// Oko, Thief of Crowns' −5 ("Exchange control of target artifact or
// creature you control and target creature an opponent controls with
// power 3 or less") declares nothing, so its first pick was priced at the
// flat OwnPermanentTarget, the price of a pump. Every permanent of the
// bot's own was then worth the same to give away. In the data190 round
// (seed 19060807, round 11) atraxa-superfriends priced the −5 at +4.68
// for each of its 7/7 flying Wurms, The Aetherspark and its commander
// Atraxa, Praetors' Voice, and took Atraxa's, the first in move order, for
// an opponent's 3/3 Elephant token. The pick it hands over now costs what
// losing it does (harmful_target.go's opponentsChoiceValue), with no
// commander discount: a commander handed to an opponent stays on the
// battlefield under their control, so it is not recast for the tax. The
// opponent's pick is priced as before.

// exchangeRowLabel reports whether an activated row's text exchanges
// control of what it targets.
func exchangeRowLabel(label string) bool {
	return strings.Contains(strings.ToLower(label), "exchange control of")
}

// exchangeRowHarmsOwn reports whether pick t of the bot's row `index` on
// src is the pick of an exchange of control that its row declares nothing
// for, so that a pick of the bot's own permanent is harm
// (Config.RemovalRowsHarmOwn).
func (p *Policy) exchangeRowHarmsOwn(src *protocol.CardView, index int, t targetRef) bool {
	if !p.cfg.RemovalRowsHarmOwn || t.Mode != 0 {
		return false
	}
	row := rowAt(src, index)
	if row == nil || !exchangeRowLabel(row.Label) {
		return false
	}
	return rowEntryFor(src, index, t) == nil
}

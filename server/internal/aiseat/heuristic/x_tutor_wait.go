package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// x_tutor_wait.go is Config.XSearchWaits (#8076): an X spell that searches
// for a card of mana value X or less (Purpose.SearchesForX: Green Sun's
// Zenith, Finale of Devastation, Chord of Calling) is held in the bot's own turn
// while next turn's X would be much bigger than this one.
//
// The cast is priced as any spell of its X, so any X of 1 or more beat a
// pass, and the bot cast its Zeniths with the mana left after the turn's
// other plays. In bot85's games Finale of Devastation was cast for X=1 on
// 22 permanents (seed 8501000, turn 11: Stitcher's Supplier) and for X=1
// on 15 (8501002, turn 8), and Green Sun's Zenith for X=3 with eleven
// sources and five lands in hand (8502003, turn 10). Next turn each had
// fifteen or more mana for the X, enough for Sheoldred, Whispering One or
// Massacre Wurm, and for Finale's +10/+10 and haste.
//
// The rule holds the cast when next turn's X, the bot's mana sources
// tapped or not plus a land drop from hand, less the spell's fixed cost,
// is at least xSearchWaitFactor times this X plus xSearchWaitMargin. An
// early Zenith for a mana creature (X=1 on two lands, X=2 on five) still
// goes: next turn's X is not that much bigger. It is read only in the
// bot's own turn with an empty stack, so an instant Chord of Calling in
// answer to an attack is left alone.

const (
	xSearchWaitFactor = 2
	xSearchWaitMargin = 3
)

// xSearchDeclined is the cast's price when the rule holds it: below a
// pass, as a declined cast's always is.
const xSearchDeclined = -1.0

// xSearchWaits reports whether the cast cp of card, an X library search,
// is better held for next turn's bigger X.
func (p *Policy) xSearchWaits(st *state, card *protocol.CardView, cp castParams) bool {
	if !p.cfg.XSearchWaits || card == nil || card.Purpose == nil || !card.Purpose.SearchesForX {
		return false
	}
	if !strings.Contains(card.ManaCost, "{X}") || !st.myTurn || len(st.view.Stack.Cards) > 0 {
		return false
	}
	x := cp.XValue
	if x <= 0 {
		return false
	}
	mm := p.manaModel(st)
	full := len(st.manaAvailable(mm)) + len(st.oneShotUnits()) + st.tappedManaUnits(mm)
	for _, h := range st.seatHand() {
		if isLand(&h) {
			full++
			break
		}
	}
	next := full - manaValue(card.ManaCost, 0)
	return next >= xSearchWaitFactor*x+xSearchWaitMargin
}

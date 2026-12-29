package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_dies.go is #6901's Config.SacrificeDiesCredit: a permanent
// the bot sacrifices is worth less to keep when its own death trigger
// pays on the way out.
//
// Korvold asked for "another permanent" and the bot gave up a Mountain
// (1.5) over Solemn Simulacrum (3.4), whose land search had already
// resolved and whose "When this creature dies, you may draw a card"
// fires as it is sacrificed. sacrificeLoss priced Solemn's body with
// both rows' utility, as if it kept them. With the switch a creature with
// a dies row (AbilityRowView.Dies) costs its body alone (its other rows
// spent or lost either way) less what the dies rows pay: the cards they
// draw at the Hand weight, anything else at Config.DeathPayoff.
//
// And a land it sacrifices costs a mana source more while the hand or
// the command zone holds a card its sources cannot yet cast (Ureni, the
// Song Unending at eight with seven lands): the land is the mana that
// card is waiting for (handNeedsMana, food_treasure.go).

var diesDrawRe = regexp.MustCompile(`draws? (a|one|two|three|\d+) cards?`)

// ownDiesCredit is what the bot's own c's dies rows pay when it dies.
func (st *state) ownDiesCredit(cfg Config, c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	// A prompt's option may carry the card without its rows or its
	// controller: read the battlefield's.
	if b := st.bf[c.InstanceID]; b != nil {
		c = b
	}
	if c.Controller != st.me || c.Unimplemented {
		return 0
	}
	var v float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if !r.Dies {
			continue
		}
		if gr := deathReturn(r); gr != nil && cfg.DeathsReadReturns && st.seat != nil {
			// #7615: a card back, if there is one (dies_returns.go).
			v += st.graveyardReturnValue(gr)
			continue
		}
		if r.Purpose != nil && r.Purpose.Draws > 0 {
			v += float64(r.Purpose.Draws) * st.w.Hand
			continue
		}
		if m := diesDrawRe.FindStringSubmatch(strings.ToLower(r.Label)); m != nil {
			n := 1
			switch m[1] {
			case "two", "2":
				n = 2
			case "three", "3":
				n = 3
			}
			v += float64(n) * st.w.Hand
			continue
		}
		if t := st.diesTokensCredit(cfg, c, r); t > 0 {
			// #8527 (dies_tokens_credit.go): Wurmcoil's two Wurms.
			v += t
			continue
		}
		v += cfg.DeathPayoff
	}
	return v
}

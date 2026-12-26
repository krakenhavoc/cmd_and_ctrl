package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// subtype_draws.go is Config.PriceSubtypeCountedDraws (#8385): a draw
// that counts the permanents of a subtype its controller controls is
// priced by the tribe on the battlefield.
//
// Champion of Dusk ("you draw X cards and you lose X life, where X is the
// number of Vampires you control") declared nothing, so its cast was a
// flat +4.56 whether it was the bot's only Vampire (one card) or its
// fourth (four), and it was cast with no other Vampire out in three of
// bot147's four casts. The card now declares DrawsCounted
// "subtype_you_control" with DrawCountSubtype "Vampire". draw_value.go
// counts the bot's permanents of that subtype, and plan_counted_draw.go
// counts the Champion itself as it enters and casts the window's other
// Vampires before it (#6655's order for Armorcraft Judge). Off, the
// arena's `heuristic-without:PriceSubtypeCountedDraws`, the cast is priced
// as it was before the draw was declared.
//
// The X life it also loses is not priced: no row declares a counted
// controller life loss, and at Commander life totals it is small beside
// the cards.

// drawsSubtypeYouControl is game.DrawCountSubtypeYouControl.
const drawsSubtypeYouControl = "subtype_you_control"

// permanentsOfSubtype counts the bot's permanents of subtype sub.
func (st *state) permanentsOfSubtype(sub string) int {
	if st.view == nil || sub == "" {
		return 0
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && st.subtypeDrawCounts(c, sub) {
			n++
		}
	}
	return n
}

// subtypeDrawCounts reports whether permanent c is of subtype sub, so it
// counts towards a "subtype_you_control" draw once it is the bot's.
func (st *state) subtypeDrawCounts(c *protocol.CardView, sub string) bool {
	return c != nil && sub != "" && hasSubtypeWord(c, strings.ToLower(sub))
}

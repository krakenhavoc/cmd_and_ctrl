package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// #7912: a planeswalker ultimate that creates a creature token for each
// land its controller controls (Garruk, Primal Hunter's −6: "Create a
// 6/6 green Wurm creature token for each land you control"). The row
// declared nothing, so it kept the flat activation less its six loyalty
// and was never fired, at 8 loyalty with eight lands on the table. It
// now declares Purpose.TokensCounted "lands_you_control", each token
// CreatureTokenPower/CreatureTokenToughness, and is priced like any other
// counted-token row (countedTokensRowValue): each token at the
// CreatureValue of a token of the declared size, the count read off the
// bot's battlefield as it stands. The loyalty it spends, and the whole
// planeswalker when it is the last counter, are costValue's as before.
//
// Behind Config.PriceLandCountedTokens; off (`heuristic-without:
// PriceLandCountedTokens`), the row keeps the flat activation price.

// tokensByLands is protocol.PurposeView.TokensCounted for "a token for
// each land you control" (game.TokenCountLandsYouControl).
const tokensByLands = "lands_you_control"

// landCountedTokensValue is what the creature tokens row purpose pp
// makes, one for each land src's controller controls, are worth to the
// bot. False with Config.PriceLandCountedTokens off.
func (p *Policy) landCountedTokensValue(st *state, src *protocol.CardView, pp *protocol.PurposeView) (float64, bool) {
	if !p.cfg.PriceLandCountedTokens || pp.CreatureTokenPower+pp.CreatureTokenToughness <= 0 {
		return 0, false
	}
	n := 0
	for _, c := range st.bfCards() {
		if c != nil && c.Controller == src.Controller && isLand(c) {
			n++
		}
	}
	if n == 0 {
		return 0, true
	}
	token := protocol.CardView{Power: pp.CreatureTokenPower, Toughness: pp.CreatureTokenToughness, IsToken: true,
		TypeLine: "Token Creature", Controller: src.Controller}
	return float64(n) * st.w.CreatureValue(&token), true
}

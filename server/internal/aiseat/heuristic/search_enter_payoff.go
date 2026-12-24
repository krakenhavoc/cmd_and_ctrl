package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_enter_payoff.go is Config.SearchEnterPayoffs (#7317): a card
// searched for is also worth the bot's own enter triggers that it, and the
// creature tokens it makes, will fire.
//
// The cast price already counts both (castEnterPayoffs for the creature
// spell, tokenPayoffValue for its declared tokens). The search price was
// the card's body alone, so with Purphoros out Goblin Matron took Krenko,
// Mob Boss, a 3/3, over Siege-Gang Commander, a 2/2 whose four bodies deal
// 8 to each opponent (judged-e5628af8-1402-s0).
//
// Only what fires is added, not the tokens' own bodies, so a search with
// no enter payoff on the board picks as before. The triggers are counted
// only when they come soon: the search puts the card onto the battlefield,
// or the bot can pay for it at its next main phase.

// searchEnterPayoffs is what the bot's battlefield pays for the entry of
// searched card c and of the creature tokens c declares.
func (p *Policy) searchEnterPayoffs(st *state, ch *protocol.PendingChoiceView, c *protocol.CardView) float64 {
	if !p.cfg.SearchEnterPayoffs || st.view == nil || st.seat == nil || c == nil || c.Unimplemented || isLand(c) {
		return 0
	}
	v := p.castEnterPayoffs(st, legal.Move{}, c, castParams{})
	ps := cardPurpose(c)
	n := ps.creatureTokens
	if ps.tokensPer != "" {
		n += st.controlledOfType(ps.tokensPer)
	}
	v += float64(n) * st.creatureEnterPayoff(p.cfg)
	if v == 0 || !p.searchedCardComesSoon(st, ch, c) {
		return 0
	}
	return v
}

// searchedCardComesSoon reports that searched card c enters or resolves
// within the bot's next turn: the search puts it onto the battlefield, or
// it goes where the bot will cast it from (the hand, the library's top, or
// a destination the prompt does not state) and the bot can pay for it
// then.
func (p *Policy) searchedCardComesSoon(st *state, ch *protocol.PendingChoiceView, c *protocol.CardView) bool {
	dest := ""
	if ch != nil {
		dest = ch.SearchDest
	}
	switch dest {
	case "battlefield":
		return true
	case "", "hand", "library":
		return p.castableNextMain(st, c)
	}
	return false
}

// castableNextMain reports that nonland card c can be paid for from the
// hand at the bot's next main phase: every permanent it controls untapped,
// with one land from the hand played untapped if it needs one. The cost is
// the printed one, as nextTurnUnlock reads it, with an X of 1; a card with
// an additional cost is not counted, nor is mana made by a sacrifice (a
// Treasure).
func (p *Policy) castableNextMain(st *state, c *protocol.CardView) bool {
	if c.ManaCost == "" || c.AdditionalCost != nil || strings.Contains(c.ManaCost, "//") {
		return false
	}
	mm := p.manaModel(st)
	cost := parseManaCost(c.ManaCost, 1)
	cost.admits = st.castAdmits(c, "hand", c.ActiveFace, 1)
	pays := func(lands ...*protocol.CardView) bool {
		_, ok := payMana(st.nextTurnWith(lands...).manaAvailable(mm), cost, nil)
		return ok
	}
	if pays() {
		return true
	}
	for i := range st.seat.Hand.Cards {
		if h := &st.seat.Hand.Cards[i]; isLand(h) && p.handLandUntappedNextTurn(st, h) && pays(h) {
			return true
		}
	}
	return false
}

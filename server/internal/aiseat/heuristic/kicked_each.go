package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kicked_each.go — #7823: a multikicker's payoff, once for each kick.
//
// Wolfbriar Elemental ("create a 2/2 green Wolf creature token for each
// time it was kicked") and Marshal's Anthem ("return up to X target
// creature cards from your graveyard to the battlefield, where X is the
// number of times this enchantment was kicked") declared nothing for the
// kicks, so every kick count was the same card at a dearer price and the
// unkicked cast won: judged-643d1bf9-495-s2 cast Wolfbriar unkicked with
// five mana up, and seed 5959004 cast the Anthem unkicked over two
// creature cards in its graveyard.
//
// The card now declares Purpose.Kicked with kicked_each: castPurpose adds
// it once for each paid kick (cp.OptionalCosts repeats the multikicker's
// position once per payment). A kicked graveyard return is priced as a
// Class level's is (graveyardReturnValue): the best creature cards the
// bot's graveyard holds, one per kick. With Config.PriceKickedEach off the
// view loses the declaration (withoutKickedEach), as before #7823.

// kickedTimes is how many times a cast pays its multikicker.
func kickedTimes(cp castParams) int { return len(cp.OptionalCosts) }

// kickedReturnValue is what a cast's kicked graveyard returns are worth.
func (st *state) kickedReturnValue(ps purposeSet) float64 {
	if ps.kickedReturns <= 0 || st.seat == nil {
		return 0
	}
	return st.graveyardReturnValue(&protocol.GraveyardReturnView{Kind: "creature", Cards: ps.kickedReturns})
}

// withoutKickedEach is v with every kicked_each purpose taken off the cards
// a cast can come from, for Config.PriceKickedEach off.
func withoutKickedEach(v protocol.GameView) protocol.GameView {
	strip := func(cards []protocol.CardView) []protocol.CardView {
		copied := false
		for i := range cards {
			p := cards[i].Purpose
			if p == nil || !p.KickedEach {
				continue
			}
			if !copied {
				cards = slices.Clone(cards)
				copied = true
			}
			q := *p
			q.Kicked, q.KickedEach = nil, false
			cards[i].Purpose = &q
		}
		return cards
	}
	if len(v.Seats) > 0 {
		v.Seats = slices.Clone(v.Seats)
	}
	for i := range v.Seats {
		s := &v.Seats[i]
		s.Hand.Cards = strip(s.Hand.Cards)
		s.Command.Cards = strip(s.Command.Cards)
		s.Graveyard.Cards = strip(s.Graveyard.Cards)
		s.Library.Cards = strip(s.Library.Cards)
	}
	v.Exile.Cards = strip(v.Exile.Cards)
	return v
}

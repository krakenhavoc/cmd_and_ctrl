package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// offspring.go is Config.PriceOffspring (#7653): a creature cast with its
// offspring cost paid is priced with the 1/1 token copy it makes.
//
// The paid cast and the plain one priced the same, so the bot took the
// first on offer, the plain one, or another creature with a better body.
// In judged-5290e795-1043-s3 Thopter Engineer with offspring is four
// creatures, two of them hasty fliers, for five mana, and the bot cast a
// single 4/5.
//
// The copy is priced as #7011 prices a token with a declared body
// (tokenBodyValue: the card's keywords and rows at 1/1), plus the enters
// effect the card declares, which the copy has too. A legendary card's
// copy goes to the legend rule (CR 704.5j) and leaves only that effect,
// unless the cost says the copy isn't legendary (Proud Parent), and one the
// bot's own entering damage kills likewise. What it would add to the bot's
// other permanents (creature-enter payoffs, #7317) is left out.
//
// Mana is no part of a cast's price, so the paid cast now beats the plain
// one as a single move. The turn plan takes only the plain cast
// (nonManaCastKeys), so the mana still goes to a second spell when the pair
// is worth more than the copy.

// The optional costs that buy a copy: the printed keyword, the one a
// permanent grants (Zinnia, Valley's Voice), and Proud Parent's.
const (
	offspringKey                 = "offspring"
	grantedOffspringKey          = "granted-offspring"
	grantedOffspringNonlegendary = "granted-offspring-not-legendary"
)

// offspringPaid is how many offspring copies the cast makes that the
// legend rule leaves, and how many in all.
func offspringPaid(card *protocol.CardView, cp castParams) (stay, all int) {
	if card == nil {
		return 0, 0
	}
	seen := map[int]bool{}
	for _, i := range cp.OptionalCosts {
		if i < 0 || i >= len(card.OptionalCosts) || seen[i] {
			continue
		}
		seen[i] = true
		switch card.OptionalCosts[i].Key {
		case offspringKey, grantedOffspringKey:
			all++
			if !isType(card, "legendary") {
				stay++
			}
		case grantedOffspringNonlegendary:
			all++
			stay++
		}
	}
	return stay, all
}

// offspringValue is what the copies the cast's offspring costs buy are
// worth.
func (p *Policy) offspringValue(st *state, card *protocol.CardView, cp castParams) float64 {
	if !p.cfg.PriceOffspring || card == nil || card.Unimplemented || !isCreature(card) {
		return 0
	}
	stay, all := offspringPaid(card, cp)
	if all == 0 {
		return 0
	}
	v := float64(all) * p.entersValue(st, card, cardPurpose(card))
	if r := entersRemoves(card); r > 0 {
		// Its removals come after the original's.
		v += p.enterRemovalValue(st, r*(1+all)) - p.enterRemovalValue(st, r)
	}
	if body := offspringBody(card); !st.doomedTokenBody(p.cfg, body) {
		v += float64(stay) * st.tokenBodyValue(p.cfg, body)
	}
	return v
}

// offspringBody is the 1/1 token copy of card.
func offspringBody(card *protocol.CardView) *protocol.CardView {
	body := *card
	body.Power, body.Toughness = 1, 1
	body.IsToken, body.SummoningSick, body.IsCommander = true, true, false
	body.AbilityRows = nil
	for _, r := range card.AbilityRows {
		// A copy that was not cast makes no copy of its own.
		if !strings.HasPrefix(r.Label, "Create a 1/1 token copy of it") {
			body.AbilityRows = append(body.AbilityRows, r)
		}
	}
	return &body
}

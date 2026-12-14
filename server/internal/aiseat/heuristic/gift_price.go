package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// gift_price.go prices a promised gift (CR 702.174, ADR 0089): "you may
// promise an opponent a gift as you cast this spell". The enumerator
// offers one cast per opponent who could receive it (legal/cast.go's
// giftRecipients), so which opponent is part of the move, and so is
// whether to promise at all.
//
// Before this file the gift cost nothing. The bot promised every gift
// whose promised cast scored at least as well as the plain one (Wear
// Down's second target was free), and gave it to the first opponent the
// enumerator listed, whoever was winning: a card, a Treasure or an extra
// turn for the seat running away with the game as readily as for the
// seat furthest behind.
//
// Now the cast is charged what the gift gives its recipient, through
// giftsValue, the price tax.go puts on a card or a token an opponent's
// tax would give them: the opposition weights' share of what that seat
// gains. ScoreEval weighs the strongest opponent twice (OpponentMean and
// OpponentMax), so a gift to the leader costs more than one to anybody
// else. Among the seats it costs the same to feed, the table's threat
// model (table_threat.go) breaks the tie towards the weakest, the seat
// the gift helps least to win. No new weight.
//
// What the gift is comes from the printed keyword, the label the cost
// carries ("Gift a card", "Gift a tapped Fish"). effects.Gift's
// constructors tie each label to its CR 702.174d–i effect, so the noun
// is the effect: a card is a draw (Hand), Food and a Treasure are a
// token (TokenWeight), a Fish and an Octopus are a creature of their
// printed size, and an extra turn is a turn (Turn). A gift whose label
// names none of them is priced as a card, the commonest gift.

// giftTieBreak is how much less a gift to a seat is worth per point of
// its threat Score: far below any real difference between two moves,
// so it only orders recipients a gift costs the same to feed.
const giftTieBreak = 1e-4

// giftCost is what promising cast `cp`'s gift costs the bot: zero when
// the cast promises none or the switch is off.
func (p *Policy) giftCost(st *state, card *protocol.CardView, cp castParams) float64 {
	if !p.cfg.PriceGifts || cp.GiftOpponent == "" || cp.GiftOpponent == st.me {
		return 0
	}
	gift := giftAmountsFor(st, giftLabel(card, cp.OptionalCosts))
	cost := -p.giftsValue(st, map[string]*giftAmounts{cp.GiftOpponent: &gift}, nil)
	return cost + giftTieBreak*st.table().Score(cp.GiftOpponent)
}

// giftLabel is the printed gift keyword among the optional costs a cast
// pays, "" when the card's view lists none.
func giftLabel(card *protocol.CardView, paid []int) string {
	if card == nil {
		return ""
	}
	for _, i := range paid {
		for _, o := range card.OptionalCosts {
			if o.Index == i && o.ChoosesOpponent && o.Key == "gift" {
				return o.Label
			}
		}
	}
	return ""
}

// giftAmountsFor reads what one gift gives its recipient off its label.
func giftAmountsFor(st *state, label string) giftAmounts {
	l := strings.ToLower(label)
	switch {
	case strings.Contains(l, "extra turn"):
		return giftAmounts{turns: 1}
	case strings.Contains(l, "octopus"):
		return giftAmounts{strength: st.w.CreatureValue(giftCreature(8))}
	case strings.Contains(l, "fish"):
		return giftAmounts{strength: st.w.CreatureValue(giftCreature(1))}
	case strings.Contains(l, "food"), strings.Contains(l, "treasure"):
		return giftAmounts{tokens: 1}
	}
	return giftAmounts{draws: 1}
}

// giftCreature is the n/n creature token a gift makes (CR 702.174g,
// 702.174i).
func giftCreature(n int) *protocol.CardView {
	return &protocol.CardView{TypeLine: "Token Creature", Power: n, Toughness: n, IsToken: true}
}

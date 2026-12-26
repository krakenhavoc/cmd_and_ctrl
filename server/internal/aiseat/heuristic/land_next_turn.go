package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_next_turn.go breaks a tie between untapped land drops from hand by
// the next turn (#8436, Config.LandDropNextTurnCasts). When no land on
// offer buys a play this turn, each untapped land has the plain
// LandValue, and landDropColourFit chose by pip demand over sources. In
// judged88's T2-05 (seed 8898200, round 2) that put a second Island
// beside Tezzeret's {U}{U} over the Forest or Plains that, with the other
// one next turn, casts Morska, Undersea Sleuth {G}{W}{U} on curve.
//
// #6765's taplandNowOverTwoTurns already searches this turn and the next
// for a tapped land against an untapped one. This uses the same search
// (spendCards, maxSpendSet, nextTurnWith, commanderTurn) between untapped
// lands: each land played now, with the best other land in hand next
// turn, scores the turn its order casts the commander and the mana value
// it spends over the two turns. Each land with the best score, when
// another untapped choice scores worse, takes landDropNextTurnFirst.
//
// Only the bot's hand, command zone and mana permanents are read, and no
// draw is assumed, as in land_two_turns.go. It applies only when every
// untapped land drop from hand has the same sequencing price, so it never
// outranks a land that buys a play this turn.

// landDropNextTurnFirst is over the colour tie-break's cap
// (landDropColourCap) and under the +0.25 sequencing prices.
const landDropNextTurnFirst = 0.21

// nextTurnScore is a land's best two-turn order: the turn it casts the
// commander (0 now, 1 next turn, 2 neither) and the mana value it spends.
type nextTurnScore struct {
	commander int
	spend     int
}

func (a nextTurnScore) beats(b nextTurnScore) bool {
	if a.commander != b.commander {
		return a.commander < b.commander
	}
	return a.spend > b.spend
}

// landDropNextTurn is landDropNextTurnFirst when land c, an untapped drop
// from hand, has a two-turn order no other untapped land drop from hand
// beats, and better than at least one of them, all of them at the same
// price this turn. Lands that tie keep the colour tie-break between them.
func (p *Policy) landDropNextTurn(st *state, m legal.Move, c *protocol.CardView) float64 {
	if !p.cfg.LandDropNextTurnCasts || st.seat == nil || !st.myTurn || c == nil || !st.inHand(c.InstanceID) || !p.landEntersUntapped(st, c) {
		return 0
	}
	base, _ := p.landDropOrder(st, m)
	mine := p.landNextTurnScore(st, c)
	worse := 0
	for _, other := range st.landChoices {
		if other.Kind != legal.KindLand || other.Source == m.Source {
			continue
		}
		alt := st.castSource(decode[castParams](other.Params).InstanceID)
		if alt == nil || !st.inHand(alt.InstanceID) || alt.Name == c.Name {
			continue
		}
		if !p.landEntersUntapped(st, alt) {
			// A tapped land on offer: the tempo rules order it.
			return 0
		}
		if v, _ := p.landDropOrder(st, other); v != base {
			return 0
		}
		theirs := p.landNextTurnScore(st, alt)
		if theirs.beats(mine) {
			return 0
		}
		if mine.beats(theirs) {
			worse++
		}
	}
	if worse == 0 {
		return 0
	}
	return landDropNextTurnFirst
}

// landNextTurnScore is land played now, untapped, and the best other land
// in hand played untapped next turn (none when there is no other): the
// commander's turn and the mana value spent over the two turns.
func (p *Policy) landNextTurnScore(st *state, land *protocol.CardView) nextTurnScore {
	if s, ok := st.landNextTurn[land.InstanceID]; ok {
		return s
	}
	if st.landNextTurn == nil {
		st.landNextTurn = map[string]nextTurnScore{}
	}
	mm := p.landSpendModel(st)
	cards := p.spendCards(st, mm)
	now, set := maxSpendSet(st.withUntappedLand(land).manaAvailable(mm), cards, 0, true)
	score := func(next *protocol.CardView) nextTurnScore {
		n, set2 := maxSpendSet(withCastSources(st.nextTurnWith(land, next).manaAvailable(mm), cards, set), cards, set, false)
		return nextTurnScore{commander: commanderTurn(cards, set, set2), spend: now + n}
	}
	best := score(nil)
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if !isLand(c) || c.InstanceID == land.InstanceID || !p.landEntersUntapped(st, c) {
			continue
		}
		if s := score(c); s.beats(best) {
			best = s
		}
	}
	st.landNextTurn[land.InstanceID] = best
	return best
}

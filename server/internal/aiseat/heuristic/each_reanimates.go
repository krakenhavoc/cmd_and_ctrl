package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// each_reanimates.go is Config.PriceEachPlayerReanimation (#7579): "each
// player puts a creature card from their graveyard onto the battlefield",
// Exhume and Crypt Champion's enters trigger.
//
// Nothing targets, so no target entry declares the return and Exhume was
// priced by its mana value: held with a Grave Titan of the bot's to return,
// and left in the graveyard by a return to hand that took the Titan. The card now declares EachPlayerReanimates.
//
// The price is the change in ScoreEval with each seat's best creature card
// on its board, as mass_return.go prices Living Death's: each player picks
// their own, so an opponent is presumed to take their best.

// eachReanimatesValue is what n creature cards back for each player are
// worth to the bot, each of mana value at most maxMV (0 is no limit). self
// is the card that does it, which does not return itself.
func (st *state) eachReanimatesValue(n, maxMV int, self *protocol.CardView) float64 {
	return st.eachReanimatesValueWith(n, maxMV, self, nil)
}

// eachReanimatesValueWith is eachReanimatesValue with the cards `extra`
// also in the bot's graveyard: a discard that would put them there
// (#8544, discard_cost_gains.go).
func (st *state) eachReanimatesValueWith(n, maxMV int, self *protocol.CardView, extra []*protocol.CardView) float64 {
	if n <= 0 || st.view == nil || st.evals[st.me] == nil {
		return 0
	}
	after := make(map[string]*SeatEval, len(st.evals))
	for id, e := range st.evals {
		after[id] = e
	}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		e := st.evals[s.ID]
		if e == nil || e.Eliminated {
			continue
		}
		var back []float64
		for j := range s.Graveyard.Cards {
			c := &s.Graveyard.Cards[j]
			if !isCreature(c) || (maxMV > 0 && manaValue(c.ManaCost, 0) > maxMV) ||
				(self != nil && c.InstanceID == self.InstanceID) {
				continue
			}
			if s.ID == st.me {
				c = st.returnedBody(c)
			}
			back = append(back, st.w.CreatureValue(c))
		}
		if s.ID == st.me {
			for _, c := range extra {
				if isCreature(c) && (maxMV <= 0 || manaValue(c.ManaCost, 0) <= maxMV) {
					back = append(back, st.w.CreatureValue(st.returnedBody(c)))
				}
			}
		}
		slices.Sort(back)
		g := 0.0
		for _, v := range back[max(len(back)-n, 0):] {
			g += v
		}
		if g == 0 {
			continue
		}
		cp := *e
		cp.Board += g
		cp.Strength += g
		after[s.ID] = &cp
	}
	return st.w.ScoreEval(after, st.me) - st.w.ScoreEval(st.evals, st.me)
}

// regrownReanimationValue is noncreature card c of the bot's graveyard,
// picked to go back to its hand, by the return it would then cast. It waits
// for its mana as cardValue's cards do. Zero with the switch off or for any
// other card.
func (st *state) regrownReanimationValue(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceEachPlayerReanimation || c == nil || c.Unimplemented || c.Purpose == nil ||
		c.Purpose.EachPlayerReanimates <= 0 || isCreature(c) {
		return 0
	}
	v := st.eachReanimatesValue(c.Purpose.EachPlayerReanimates, c.Purpose.EachPlayerReanimatesMaxMV, c)
	if manaValue(c.ManaCost, 0) > st.myMana+1 {
		v *= 0.6
	}
	return v
}

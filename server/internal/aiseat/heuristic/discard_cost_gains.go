package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// discard_cost_gains.go is Config.DiscardCostSeesGains (#8544): an
// activated row's discard cost is credited what the discarded card does in
// the graveyard, as #7242's discardGains credits a discard prompt.
//
// Survival of the Fittest's "{G}, Discard a creature card" was offered 209
// times in bot194's reanimator games and never used: discardsCost (#2016)
// charged the creature's keep value in hand, and nothing read that the bot
// held Exhume to put it onto the battlefield. On seed 19400004 the bot sat
// on Sheoldred, Whispering One, Exhume and Survival for four turns, the
// activation priced at −4.14 to −8.10. Putrid Imp's "Discard a card" was
// the same (0 of 297).
//
// With the switch on, the discard cost is credited the larger of:
//
//   - discardGains for the cards it names (ch nil, as the cleanup
//     discard is priced): a targeted reanimation the server lists in the
//     seat's `hand_from_graveyard` that the bot can use, less what that
//     spell could return already;
//   - for each untargeted mass return in the bot's hand that its mana can
//     cast (manaShort, as reanimationReady reads a targeted one), what the
//     discarded creature cards add to it: Exhume's and Crypt Champion's
//     return (EachPlayerReanimates) by the change in eachReanimatesValue,
//     so the creatures the opponents get back weigh against it, and Living
//     Death's (ReturnsGraveyardCreatures) by the bot's board growing by
//     them, as ScoreEval reads it.
//
// A permanent that always exiles the bot's discards takes the credit
// away. Off (the baseline and `heuristic-without:DiscardCostSeesGains`) a
// discard cost is priced by what the cards are worth in hand.

// discardCostGains is what discarding `ids` as an activated row's cost
// gets the bot (see the file comment).
func (p *Policy) discardCostGains(st *state, ids []string) float64 {
	if !p.cfg.DiscardCostSeesGains || len(ids) == 0 || st.seat == nil || st.exilesDiscards() == exilesDiscardAlways {
		return 0
	}
	var binned []*protocol.CardView
	for _, id := range ids {
		if c := st.mine[id]; c != nil && isCreature(c) {
			binned = append(binned, c)
		}
	}
	best := p.discardGains(st, nil, ids)
	if len(binned) == 0 {
		return max(best, 0)
	}
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if contains(ids, c.InstanceID) || c.Unimplemented || c.Purpose == nil || st.manaShort(p.cfg, c, st.manaSources(), "") > 0 {
			continue
		}
		switch {
		case c.Purpose.EachPlayerReanimates > 0:
			n, mv := c.Purpose.EachPlayerReanimates, c.Purpose.EachPlayerReanimatesMaxMV
			gain := st.eachReanimatesValueWith(n, mv, c, binned) - max(st.eachReanimatesValue(n, mv, c), 0)
			best = max(best, gain)
		case returnsGraveyardCreatures(c):
			best = max(best, st.ownBoardGain(binned))
		}
	}
	return max(best, 0)
}

// ownBoardGain is what the creature cards `cs` added to the bot's board
// are worth by ScoreEval.
func (st *state) ownBoardGain(cs []*protocol.CardView) float64 {
	e := st.evals[st.me]
	if e == nil {
		return 0
	}
	g := 0.0
	for _, c := range cs {
		g += st.w.CreatureValue(st.returnedBody(c))
	}
	after := make(map[string]*SeatEval, len(st.evals))
	for id, v := range st.evals {
		after[id] = v
	}
	cp := *e
	cp.Board += g
	cp.Strength += g
	after[st.me] = &cp
	return st.w.ScoreEval(after, st.me) - st.w.ScoreEval(st.evals, st.me)
}

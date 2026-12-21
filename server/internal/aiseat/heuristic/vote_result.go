package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// vote_result.go is #7026's Config.VoteByResult: the last ballot of an
// open vote over permanents is priced by the result it makes.
//
// Council's Judgment exiles each permanent with the most votes or tied
// for most. voteValue priced a ballot by its option alone, plus half a
// point for each vote it already had, so in the data18 round (56206 A,
// turn 21) the last voter, seeing Atraxa (an opponent's) and Vraska
// (its own, stolen) at one vote each, voted for an opponent's Insect
// token: a three-way tie that exiled all three, Vraska included. A vote
// for Atraxa made it 2-1 and kept Vraska.
//
// The bot knows the result only when its ballot is the last: every other
// live seat has voted, and this is its last vote. A secret vote shows a
// zero tally, so it is not read. Then each option is priced by the
// options that end with the most votes once this ballot is added: an
// opponent's permanent as the removal the vote is (cardTargetValue under
// PricePickedRemoval, else permanentValue), the bot's own against it.
// Earlier ballots keep voteValue's rule.

// lastVoteResult prices a ballot for option opt by the permanents the
// vote's result removes. False when the ballot is not known to be the
// last, or an option's permanent is not shown.
func (st *state) lastVoteResult(cfg Config, ch *protocol.PendingChoiceView, opt int) (float64, bool) {
	v := ch.CouncilVote
	if v.Secret || v.Choice || v.Zone != "" || len(v.Tally) != len(v.Options) || v.VotesLeft > 1 {
		return 0, false
	}
	voted := map[string]bool{st.me: true}
	for _, b := range v.Ballots {
		voted[b.Voter] = true
	}
	for _, id := range v.Voted {
		voted[id] = true
	}
	for id, e := range st.evals {
		if e != nil && !e.Eliminated && !voted[id] {
			return 0, false
		}
	}
	cards := make(map[int]*protocol.CardView, len(v.Options))
	for i, o := range v.Offered {
		if o >= 0 && i < len(ch.PickOptions) && len(ch.PickOptions[i].Cards) > 0 {
			c := &ch.PickOptions[i].Cards[0]
			if live := st.bf[c.InstanceID]; live != nil {
				c = live
			}
			cards[o] = c
		}
	}
	top := 0
	for i, n := range v.Tally {
		if i == opt {
			n++
		}
		top = max(top, n)
	}
	var sum float64
	for i, n := range v.Tally {
		if i == opt {
			n++
		}
		if n != top {
			continue
		}
		c := cards[i]
		if c == nil || st.bf[c.InstanceID] == nil {
			return 0, false
		}
		switch {
		case c.Controller == st.me:
			sum -= st.permanentValue(c)
		case cfg.PricePickedRemoval:
			sum += st.cardTargetValue(cfg, c.InstanceID)
		default:
			sum += st.permanentValue(c)
		}
	}
	return 1 + sum, true
}

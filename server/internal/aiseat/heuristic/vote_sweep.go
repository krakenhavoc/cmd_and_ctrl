package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// vote_sweep.go is Config.PriceVoteSweeps (#7777): a sweep the votes
// decide, priced by the votes it expects.
//
// Mob Verdict ("each player secretly votes for another player; for each
// vote an opponent received, 2 damage to that player and each creature
// that player controls; for each vote you received, draw a card")
// declared no purpose and sat at the flat cast price: about 3 casts in
// 150 windows. Declared as a Partial opponents-only sweep alone, it was
// priced at half a single strike on every opponent, and the cast rate did
// not move (bot51, 5 / 92 windows against 4 / 82).
//
// The card now declares Sweep.ByVote. With the switch, the cast is worth
// what the expected votes do:
//
//   - The voters. The caster's own vote goes to one of its opponents,
//     taken here as any of them alike: the price does not lean on which
//     one the bot's ballot names. Each opponent votes for another
//     opponent, as the card's own ballot hints have them (a vote on the
//     caster only draws the caster a card), alike among them; with one
//     opponent left, that opponent can only vote for the caster.
//   - The creatures. An opponent who receives m votes takes m strikes,
//     each one settled before the next, so a creature of theirs with
//     toughness up to 2m dies. Each strike's share is the sweep price
//     (sweepValueFor, threat and all) of the one more strike on that
//     opponent's creatures, times the chance they receive that many votes.
//   - The players. 2 damage a vote at DamageToOpponent, capped at the
//     player's life, and LethalBonus times the chance the votes kill.
//   - The caster's draws: the votes the caster expects, at drawsValue.
//
// Off (the baseline and the arena's `heuristic-without:PriceVoteSweeps`)
// the sweep is priced as any other Partial sweep.

// voteSweepCap is the most strikes one opponent is priced for: past
// three votes (6 damage) the next strike's chance is small and the
// creatures left to kill are few.
const voteSweepCap = 3

// splitVoteSweeps is sweeps less the ByVote ones, and those, when the
// Config prices them.
func (p *Policy) splitVoteSweeps(sweeps []protocol.SweepView) (rest, byVote []protocol.SweepView) {
	if !p.cfg.PriceVoteSweeps {
		return sweeps, nil
	}
	for _, s := range sweeps {
		if s.ByVote && s.OpponentsOnly && s.How == "damage" && s.Amount > 0 {
			byVote = append(byVote, s)
		} else {
			rest = append(rest, s)
		}
	}
	return rest, byVote
}

// voteSweepValue is what one ByVote sweep's expected votes are worth to
// the bot as its caster: the creatures and the life they take, and the
// cards the caster draws.
func (p *Policy) voteSweepValue(st *state, sw protocol.SweepView, self *protocol.CardView) float64 {
	var live []*SeatEval
	for _, o := range st.opps {
		if o != nil && !o.Eliminated {
			live = append(live, o)
		}
	}
	k := len(live)
	if k == 0 {
		return 0
	}
	strike := sw
	strike.ByVote, strike.Partial = false, false
	var v float64
	for _, o := range live {
		dist := opponentVotes(k)
		// The creatures: one more strike at a time.
		spares := map[string]bool{}
		for i := range st.view.Battlefield.Cards {
			if c := &st.view.Battlefield.Cards[i]; c.Controller != o.ID {
				spares[c.InstanceID] = true
			}
		}
		prev := 0.0
		for m := 1; m <= voteSweepCap && m < len(dist); m++ {
			at := atLeast(dist, m)
			if at <= 0 {
				break
			}
			strike.Amount = sw.Amount * m
			cur := st.sweepValueFor(p.cfg, []protocol.SweepView{strike}, 0, spares)
			v += at * (cur - prev)
			prev = cur
		}
		// The player.
		if o.CantLoseLife {
			continue
		}
		life := max(o.Life, 0)
		for m, pr := range dist {
			dmg := sw.Amount * m
			v += pr * p.cfg.DamageToOpponent * float64(min(dmg, life))
			if life > 0 && dmg >= life {
				v += pr * p.cfg.LethalBonus
			}
		}
	}
	// The caster's draws: with one opponent, its only vote is the caster.
	if k == 1 {
		v += p.drawsValue(st, 1, self)
	}
	return v
}

// opponentVotes is the distribution of the votes one of the caster's k
// live opponents receives (index m: the chance of m votes): the caster's
// vote, on any of the k alike, and each of the other k-1 opponents', on
// any of the opponents other than itself alike. With k == 1 the
// opponent receives the caster's vote only.
func opponentVotes(k int) []float64 {
	dist := []float64{1}
	add := func(p float64) {
		next := make([]float64, len(dist)+1)
		for m, q := range dist {
			next[m] += q * (1 - p)
			next[m+1] += q * p
		}
		dist = next
	}
	add(1 / float64(k))
	if k > 1 {
		for j := 0; j < k-1; j++ {
			add(1 / float64(k-1))
		}
	}
	return dist
}

// atLeast is the chance of m or more in dist.
func atLeast(dist []float64, m int) float64 {
	var s float64
	for i := m; i < len(dist); i++ {
		s += dist[i]
	}
	return s
}

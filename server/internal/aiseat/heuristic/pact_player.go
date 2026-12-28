package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// pact_player.go is Config.PactPicksWeakestSeat (#9072): an Aura on a
// player that draws cards for that player as well as for the bot is a pact,
// not a Curse.
//
// Tenuous Truce ("Enchant opponent. At the beginning of enchanted
// opponent's end step, you and that player each draw a card") was priced
// as damage at the player, or as a Curse, both times the leader premium. So
// with no seat close to dying it went on the table leader (seed 8030133,
// turn 14: 3.00 there, 2.40 at each other seat) and gave the seat that was
// winning a card a round.
//
// The card now declares EnchantedPlayerDraws. At a seat the pact is worth
//
//   - the bot's own cards, the same wherever it goes;
//   - less that seat's, at the weight ScoreEval gives the opposition, by
//     the seat's share of the opponents' threat: every card of a lone
//     opponent's, less of one of three, most of the leader's;
//   - by the lasting life share a Curse has (cursedSeatValue): both draw
//     only while that player is in the game.

// pactDraws is how many cards casting card gives the player it enchants,
// 0 for any other card and with the switch off.
func (p *Policy) pactDraws(card *protocol.CardView, targets []targetRef) int {
	if !p.cfg.PactPicksWeakestSeat || !cursesPlayer(card, targets) || card.Purpose == nil || card.Purpose.Aura == auraBenefit {
		return 0
	}
	return card.Purpose.EnchantedPlayerDraws
}

// pactTargetsValue is what the cast's targets are worth when card is such a
// pact, false for any other cast.
func (p *Policy) pactTargetsValue(st *state, card *protocol.CardView, targets []targetRef) (float64, bool) {
	n := p.pactDraws(card, targets)
	if n <= 0 {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		if t.Kind != "player" {
			v += st.targetsValue(p.cfg, []targetRef{t})
			continue
		}
		v += float64(n) * st.w.Hand * (1 - st.oppositionShare(t.ID)) * st.lastingShare(t.ID)
	}
	return v, true
}

// oppositionShare is the weight a unit of strength given to opponent seat
// carries: ScoreEval's opposition weights, by the seat's share of the live
// opponents' threat. Evenly split when none of them is a threat.
func (st *state) oppositionShare(seat string) float64 {
	threat := func(id string) float64 {
		return max(st.w.Threat(st.evals[id]), 0)
	}
	var sum float64
	n := 0
	for _, o := range st.opps {
		if e := st.evals[o.ID]; e != nil && !e.Eliminated {
			sum += threat(o.ID)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	w := st.w.OpponentMean + st.w.OpponentMax
	if n == 1 && st.w.lastOpponentOnce {
		w = st.w.OpponentMean
	}
	if sum <= 0 {
		return w / float64(n)
	}
	return w * threat(seat) / sum
}

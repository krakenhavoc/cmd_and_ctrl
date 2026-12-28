package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// gift_draw_payoffs.go is Config.GiftDrawPayoffs (#7617): a card given to
// an opponent is priced with what that opponent's board makes of it.
//
// Ms. Bumbleflower's "target opponent draws a card" went to the seat with
// Psychosis Crawler over a stronger seat with no use for a draw
// (judged-5f1c08d8-1349-s3): the Crawler took a life from the bot and grew
// with the extra card.
//
// giftsValue adds, for each card a live opponent draws, for each of that
// opponent's permanents:
//
//   - one firing of each triggered row that declares Fires "you_draw":
//     the life each of its opponents loses and the damage it deals them
//     (Psychosis Crawler), the damage it may aim at the bot (Niv-Mizzet,
//     the worst of its targets, as drawPunish reads Orcish Bowmasters),
//     the life it gains (Horizon Chimera) and the tokens it makes (The
//     Locust God);
//   - a point of power and toughness for a creature whose size counts its
//     controller's hand (Purpose.SizeCounts "hand").

// withDrawPayoffs is gifts with those payoffs added; gifts itself when
// there are none or the switch is off. The caller's map is not touched.
func (p *Policy) withDrawPayoffs(st *state, gifts map[string]*giftAmounts) map[string]*giftAmounts {
	if !p.cfg.GiftDrawPayoffs || st.view == nil {
		return gifts
	}
	out, copied := gifts, false
	at := func(seat string) *giftAmounts {
		if !copied {
			out, copied = make(map[string]*giftAmounts, len(gifts)+1), true
			for id, g := range gifts {
				c := *g
				out[id] = &c
			}
		}
		if out[seat] == nil {
			out[seat] = &giftAmounts{}
		}
		return out[seat]
	}
	// The battlefield's order, so the sums are the same in every run.
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		g := gifts[c.Controller]
		if c.Controller == st.me || g == nil || g.draws <= 0 || c.Unimplemented {
			continue
		}
		if e := st.evals[c.Controller]; e == nil || e.Eliminated {
			continue
		}
		if c.Purpose != nil && c.Purpose.SizeCounts == "hand" && isCreature(c) {
			at(c.Controller).strength += float64(g.draws) * (st.w.Power + st.w.Toughness)
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "you_draw" {
				continue
			}
			pp, n := r.Purpose, g.draws
			if pp.OncePerTurn {
				n = 1
			}
			if pp.LoseLifeEachOpponent > 0 || pp.DamageEachOpponent > 0 {
				for seat, e := range st.evals {
					if !st.sameLife(seat, c.Controller) && e != nil && !e.Eliminated {
						at(seat).lifeLoss += n * pp.LoseLifeEachOpponent
						at(seat).damage += n * pp.DamageEachOpponent
					}
				}
			}
			if d := worstTargetDamage(pp); d > 0 {
				at(st.me).damage += n * d
			}
			if pp.LifeGain > 0 {
				at(c.Controller).lifeGain += n * pp.LifeGain
			}
			if b := tokenBody(pp); b != nil && pp.CreatureTokens > 0 {
				at(c.Controller).strength += float64(n*pp.CreatureTokens) * st.w.CreatureValue(b)
			} else if pp.Tokens > 0 {
				at(c.Controller).tokens += n * pp.Tokens
			}
		}
	}
	return out
}

// worstTargetDamage is the most damage one of a row's target entries deals.
func worstTargetDamage(pp *protocol.PurposeView) int {
	d := 0
	if pp.Targets != nil {
		for _, t := range *pp.Targets {
			d = max(d, t.Damage)
		}
	}
	return d
}

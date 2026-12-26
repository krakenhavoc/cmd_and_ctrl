package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// crack_lifelink.go is Config.KeepCountsLifelink (#8478, judged93): an
// attacker with lifelink is charged for leaving home against the
// crack-back read at the life its own hit gains.
//
// keepValue prices an attacker's absence by the crack-back read at the
// bot's life now. A lifelink attacker gains its power in this combat
// (CR 702.15b), whether it hits the player or the creature that blocks
// it, before any opponent swings. In judged93's `judged-c2fb9c43-1406-s1`
// (seed 9310305, round 7) the bot was at 13 life with Archangel of Thune,
// two other fliers and Adeline, Resplendent Cathar, and two opponents had
// no flier or reach. At 13 the read lost 8.42 with Archangel gone, so
// nothing attacked. At 17, the life her hit takes it to, the read with
// her gone is cheaper than the one with her home at 13.
//
// The gain is not counted where it may not come: the bot can't gain life,
// or an untapped creature that could block the attacker stops its damage
// first, by first strike that kills it or by protection from it. A
// blocker with lifelink is read the same way already (clamp_host.go's
// neededBlockCostNow).

// attackLifelinkGain is the life atk's own combat damage gains the bot
// this combat, for keepValue's crack-back: its power with lifelink, or 0.
func (p *Policy) attackLifelinkGain(st *state, atk *protocol.CardView) int {
	if !p.cfg.KeepCountsLifelink || !hasKeyword(atk, "lifelink") || st.seat == nil ||
		st.seat.CantGainLife || st.seat.LifeTotalLocked || st.myEval == nil {
		return 0
	}
	power := combatPower(atk)
	if power <= 0 {
		return 0
	}
	first := hasKeyword(atk, "first strike") || hasKeyword(atk, "double strike")
	for _, o := range st.opps {
		if o == nil || o.Eliminated {
			continue
		}
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != o.ID || c.Tapped || !isCreature(c) || !couldBlock(st, o.ID, atk, c) {
				continue
			}
			if protectedFrom(c, atk) {
				return 0
			}
			if !first && (hasKeyword(c, "first strike") || hasKeyword(c, "double strike")) && kills(c, atk) {
				return 0
			}
		}
	}
	return power
}

// lifelinkState is st with the bot's life raised by gain, for a crack-back
// read: a copy, so st and its memo are untouched.
func lifelinkState(st *state, gain int) *state {
	if gain <= 0 {
		return st
	}
	s, ev := *st, *st.myEval
	ev.Life += gain
	s.myEval = &ev
	return &s
}

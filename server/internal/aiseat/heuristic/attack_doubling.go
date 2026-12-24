package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_doubling.go is Config.PriceAttackDoubling (#7653): a creature
// whose own attack doubles the +1/+1 counters on the bot's creatures is
// cast for that attack as well as its body.
//
// judged-7ea176bd-609-s2: Kalonian Hydra enters with four counters, and
// its first attack makes it an 8/8 and grows every other creature with a
// counter on it. The row declares `self_attacks` and
// `doubles_team_counters`, which priced removing an opponent's Hydra
// (#6921) and nothing else, so the bot's own was a 4/4 trampler, below a
// 3/3 commander.
//
// The price is one doubling, of the counters the creature enters with and
// those on the bot's creatures now, times the bot's counter doublers, at
// the weights team_counters.go prices an activated doubling with. It
// counts engineCombatShare of it: the creature must live to attack.

// attackDoublingValue is what casting c adds through such a row, with x
// the X announced.
func (p *Policy) attackDoublingValue(st *state, c *protocol.CardView, x int) float64 {
	if !p.cfg.PriceAttackDoubling || c == nil || c.Unimplemented || !isCreature(c) || hasKeyword(c, "defender") {
		return 0
	}
	rows := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_attacks" && r.Purpose.DoublesTeamCounters {
			rows++
		}
	}
	if rows == 0 {
		return 0
	}
	n := st.teamPlusOneCounters()
	if c.Purpose != nil && c.Purpose.EntryCounters != nil {
		for _, e := range *c.Purpose.EntryCounters {
			switch {
			case e.Kind != "+1/+1":
			case e.AmountIsX:
				n += x
			default:
				n += e.Amount
			}
		}
	}
	return float64(rows*n*st.counterMultiplier()) * (st.w.Power + st.w.Toughness) * engineCombatShare
}

package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// keyword_counter_pick.go is Config.PriceKeywordCounters (#7834): "put
// your choice of a first strike, vigilance, or lifelink counter on it".
//
// judged58's seed 8058404 (round 11) had The Night of the Doctor's chapter
// II return Drana, Liberator of Malakir, who has flying and first strike,
// and ask which counter to put on her. The options were unpriced
// ("unrecognised choice"), so the first, first strike, won: a counter
// that does nothing on Drana, while lifelink or vigilance would have
// added a keyword for good.
//
// The options now carry their keyword and the creature it goes on
// (Grants, GrantsTo), marked GrantsStays: a keyword counter stays (CR
// 122.1b), unlike #7554's "gains … until end of turn". With the switch,
// an option is worth what its keyword does now (keywordGain), but never
// less than keywordCounterFloor on a creature of the bot's own that lacks
// it, since a lasting keyword pays on later turns too. A keyword the
// creature already has is worth nothing. Off (the baseline) every option
// scores the same and the first is taken.

// keywordCounterFloor is what a lasting keyword is worth on a creature of
// the bot's own that lacks it, whatever it does this turn.
const keywordCounterFloor = 0.25

// keywordCounterOptionValue prices one keyword-counter option.
func (p *Policy) keywordCounterOptionValue(st *state, opt protocol.PickOptionView) (float64, string, bool) {
	if !p.cfg.PriceKeywordCounters || opt.Grants == "" {
		return 0, "keyword counter: not priced", true
	}
	v := 0.0
	for _, id := range opt.GrantsTo {
		c := st.bf[id]
		if c == nil || c.Controller != st.me || !isCreature(c) || hasKeyword(c, opt.Grants) {
			continue
		}
		v += max(p.keywordGain(st, c, opt.Grants, nil), keywordCounterFloor)
	}
	if v <= 0 {
		return 0, "keyword counter: " + opt.Grants + " adds nothing", true
	}
	return v, "keyword counter: " + opt.Grants, true
}

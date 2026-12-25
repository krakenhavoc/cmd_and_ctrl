package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// double_counter_pick.go is Config.PriceDoubleCounterPicks (#8113, data87):
// a trigger that doubles the counters on the permanents it targets
// (Strixhaven Rivalry's chaos, "double the number of each kind of counter
// on any number of target permanents you control"; Deepglow Skate's enters,
// on any permanents; the other effects.B17DoubleCountersOn rows) was priced
// like any other pick, +0.40 a target, so the first set offered won. In
// seed 8087102's round 7 heuristic3 doubled the counters on a Forest and a
// once-countered Llanowar Elves beside Cazur, Ruthless Stalker with five.
//
// With the switch on, a pick is priced by what doubling adds on each
// target, which is putting as many again (CR 701.10e):
//
//   - +1/+1 counters on the bot's own creature at counterHostGain, the
//     price #7618 gives the same counters put there;
//   - every other counter at counterUnit a counter: loyalty and other kinds
//     help their controller, -1/-1 counters hurt it;
//   - each of those the other way round on an opponent's permanent.
//
// A permanent with no counters adds nothing, so a land is no longer a pick.

// counterUnit is a doubled counter's price, on the scale of a +1/+1
// counter's half power: Weights.Power times this.
const counterUnit = 0.5

// doublesCountersPick reports whether ch's clause doubles the counters on
// what it picks, read from its wording.
func (st *state) doublesCountersPick(ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.PickTarget == nil {
		return false
	}
	text := st.ownPickText(ch)
	return strings.Contains(text, "double the number of each kind of counter") ||
		strings.Contains(text, "double the counters")
}

// doubleCounterPickValue prices a counter-doubling pick of targets. ok is
// false with the switch off, for any other pick, and when a target is not
// a permanent.
func (p *Policy) doubleCounterPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceDoubleCounterPicks || !st.doublesCountersPick(ch) {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil {
			return 0, false
		}
		v += p.doubledCountersGain(st, c)
	}
	return v, true
}

// doubledCountersGain is what doubling every kind of counter on c is worth
// to the bot.
func (p *Policy) doubledCountersGain(st *state, c *protocol.CardView) float64 {
	if c.CantHaveCounters || len(c.Counters) == 0 {
		return 0
	}
	unit := counterUnit * st.w.Power
	own := c.Controller == st.me
	var v float64
	for kind, n := range c.Counters {
		if n <= 0 {
			continue
		}
		switch {
		case kind == "+1/+1" && own && isCreature(c):
			v += p.counterHostGain(st, c, n)
		case kind == "-1/-1":
			if own {
				v -= unit * float64(n)
			} else {
				v += unit * float64(n)
			}
		case own:
			v += unit * float64(n)
		default:
			v -= unit * float64(n)
		}
	}
	return v
}

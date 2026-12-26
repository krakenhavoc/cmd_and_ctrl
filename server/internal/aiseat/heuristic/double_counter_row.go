package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// double_counter_row.go is Config.PriceDoubleCounterRows (#8442): an
// activated row that doubles the counters on its target is priced by what
// the doubling adds there, as #8113's pick is (double_counter_pick.go).
//
// #8113 priced the trigger picks. An activated row that targets as it is
// announced (Vorel of the Hull Clade's "{G}{U}, {T}: Double the number of
// each kind of counter on target artifact, creature, or land") reaches the
// move pricer with its target in the move, and the row declares no
// purpose, so each target was priced as a harmful pick: removal of an
// opposing creature, by its size. In judged89's seed 8909207, round 14,
// the bot doubled the counters on heuristic3's Demolisher Spawn, a 7/7
// whose only counters were two finality counters (+14.60), while its own
// Hakbal's +1/+1 counter was +0.42.
//
// With the switch on, such a row's targets are priced by
// doubledCountersGain: an own creature's +1/+1 counters at
// counterHostGain, every other kind at counterUnit a counter, and each the
// other way round on an opponent's permanent. A permanent with no counters
// adds nothing.

// doublesCountersText reports whether a row's wording doubles the counters
// on its target.
func doublesCountersText(label string) bool {
	l := strings.ToLower(label)
	return strings.Contains(l, "double the number of each kind of counter on target") ||
		strings.Contains(l, "double the counters on target")
}

// doubleCounterRowPicks takes the permanent targets of src's activated row
// at index out of targets when the row doubles counters, and returns what
// doubling adds on them. With the switch off, or for any other row,
// targets come back as they are.
func (p *Policy) doubleCounterRowPicks(st *state, src *protocol.CardView, index int, targets []targetRef) ([]targetRef, float64) {
	if !p.cfg.PriceDoubleCounterRows || len(targets) == 0 {
		return targets, 0
	}
	row := rowAt(src, index)
	if row == nil || !doublesCountersText(row.Label) {
		return targets, 0
	}
	var rest []targetRef
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil {
			rest = append(rest, t)
			continue
		}
		v += p.doubledCountersGain(st, c)
	}
	return rest, v
}

package heuristic

import (
	"regexp"
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// adapt.go is Config.PriceAdapt (#6665): an adapt row of the bot's own
// creature ("{3}{G}{G}: Adapt 3": if this creature has no +1/+1 counters
// on it, put three +1/+1 counters on it, CR 701.46a) is priced by the
// counters it puts, as #5083 prices a declared source counter.
//
// The nineteen adapt rows in the catalog declare only `answers: [pump]`,
// so they kept the flat activation price and were never used: Incubation
// Druid's Adapt 3 was offered in 249 windows of #3615's round 13 judged
// study and taken in none (best price 0.50). The count is the row's
// label, "Adapt N", which every adapt row is written as. With a +1/+1
// counter already on the creature, adapt does nothing, and the row is
// below passing.

var adaptRe = regexp.MustCompile(`: Adapt (\d+)\.?$`)

// adaptClauseRe is an adapt row whose label goes on after the keyword
// (#8001): Pteramander's "{7}{U}: Adapt 4. This ability costs {1} less
// to activate for each instant and sorcery card in your graveyard." and
// Etherium Pteramander's artifact-count reduction. Read with
// Config.AdaptReadsCostClause on.
var adaptClauseRe = regexp.MustCompile(`: Adapt (\d+)\. `)

// idleAdapt prices an adapt row whose creature already has a +1/+1
// counter: it puts none.
const idleAdapt = -0.25

// adaptCount is the N of an "Adapt N" row, 0 for any other row. With
// clause set, a row whose label goes on after "Adapt N." counts too.
func adaptCount(row *protocol.ActivatedAbilityView, clause bool) int {
	if row == nil {
		return 0
	}
	m := adaptRe.FindStringSubmatch(row.Label)
	if m == nil && clause {
		m = adaptClauseRe.FindStringSubmatch(row.Label)
	}
	if m == nil {
		return 0
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0
	}
	return n
}

// adaptValue prices an adapt row of the bot's own creature src: its N
// counters at the source-counter price, or idleAdapt when src already
// has a +1/+1 counter. False with Config.PriceAdapt off or for a row
// that is not adapt.
func (p *Policy) adaptValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	n := adaptCount(row, p.cfg.AdaptReadsCostClause)
	if !p.cfg.PriceAdapt || n <= 0 || src == nil || st.bf[src.InstanceID] == nil || src.Controller != st.me || !isCreature(src) {
		return 0, false
	}
	if src.Counters["+1/+1"] > 0 {
		return idleAdapt, true
	}
	return (st.w.Power + st.w.Toughness) * float64(n), true
}

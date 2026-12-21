package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_free_rows.go — #7120: a {T} row left unused before the bot's
// untap step.
//
// Mikaeus, the Lunarch's "{T}, Remove a +1/+1 counter from Mikaeus: Put a
// +1/+1 counter on each other creature you control" declares only that it
// answers with a pump, so it was the flat ActivateBase less a blocker
// tapped and lost to passing in an opponent's last main phase, where the
// tap costs nothing: there is no combat left before the bot untaps.
//
// With Config.FreeRowsBeforeUntap:
//   - tapCreatureCost (windows.go) charges nothing in an opponent's
//     postcombat main phase when the bot's turn is next, as it already
//     charges nothing in that turn's end step (st.beforeMyUntap): no
//     combat comes before the bot's untap step either way;
//   - a row whose declared purpose puts no team counters but whose label
//     reads "put a +1/+1 counter on each other creature you control" (or
//     "each creature you control") is priced as Leyline of Abundance's
//     declared row is (teamCountersPutValue), over the creatures it
//     reaches, less a +1/+1 counter its cost removes from its own source.

// lateBeforeMyUntap reports whether the window is an opponent's
// postcombat main phase with the bot's turn next and no main phase or
// combat left in this turn.
func (st *state) lateBeforeMyUntap() bool {
	if st.myTurn || st.step != "postcombat_main" || mainPhaseUpcoming(st.view) {
		return false
	}
	ns := nextTurnSeat(st.view)
	return ns >= 0 && st.view.Seats[ns].ID == st.me
}

// teamCounterLabel reads a row's label for the +1/+1 counter it puts on
// each creature its controller controls: 1 and whether the source is
// left out ("each other creature"), 0 when the label says neither.
func teamCounterLabel(label string) (n int, others bool) {
	l := strings.ToLower(label)
	switch {
	case strings.Contains(l, "put a +1/+1 counter on each other creature you control"):
		return 1, true
	case strings.Contains(l, "put a +1/+1 counter on each creature you control"):
		return 1, false
	}
	return 0, false
}

// labelTeamCountersValue prices a row of the bot's own whose label, not
// its declared purpose, says it puts a +1/+1 counter on each creature
// the bot controls, and whether row is such a row.
func (p *Policy) labelTeamCountersValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.FreeRowsBeforeUntap || !p.cfg.PriceTeamCounters || src == nil || row == nil || src.Controller != st.me {
		return 0, false
	}
	if row.Purpose != nil && (row.Purpose.TeamCounters > 0 || row.Purpose.DoublesTeamCounters) {
		return 0, false
	}
	per, others := teamCounterLabel(row.Label)
	if per == 0 {
		return 0, false
	}
	n := 0
	for _, b := range st.bf {
		if b.Controller != st.me || !isCreature(b) || b.CantHaveCounters || (others && b.InstanceID == src.InstanceID) {
			continue
		}
		n++
	}
	if n == 0 {
		return idleCounterDoubling, true
	}
	w := st.w.Power + st.w.Toughness
	v := float64(n*per*st.counterMultiplier()) * w
	if row.CounterCostSelf && row.CounterCostKind == "+1/+1" {
		v -= float64(row.CounterCostN) * w
	}
	return v, true
}

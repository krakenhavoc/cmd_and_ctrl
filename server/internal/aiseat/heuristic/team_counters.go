package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_counters.go — #6595: gruul-counters' never-used activations.
//
// Bristly Bill, Spine Sower's "{3}{G}{G}: Double the number of +1/+1
// counters on each creature you control" declared only that it answers
// with a pump, so it was priced at the flat ActivateBase (0.20 after
// its mana) whatever the board held, and in 24 logged games it was
// offered in 45 windows and taken in none, some of them with five or
// more counters on the bot's creatures and the mana idle. The row now
// declares `doubles_team_counters` (Purpose.DoublesTeamCounters), and
// with Config.PriceTeamCounters it is worth the counters it puts: as
// many as the bot's creatures carry, times the counter doublers it
// controls (Branching Evolution turns the doubling into a tripling),
// each at a creature's Power and Toughness weights, as
// expectedPlusOneCounters prices a doubler's counters. With no counter
// to double it is worth less than passing.

// idleCounterDoubling prices a doubling with no +1/+1 counter on any of
// the bot's creatures: below passing.
const idleCounterDoubling = -0.25

// teamCountersValue prices a row of the bot's own that doubles the +1/+1
// counters on each creature it controls, and whether row is such a row.
func (p *Policy) teamCountersValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceTeamCounters || src == nil || row == nil || row.Purpose == nil || !row.Purpose.DoublesTeamCounters || src.Controller != st.me {
		return 0, false
	}
	n := st.teamPlusOneCounters()
	if n == 0 {
		return idleCounterDoubling, true
	}
	return float64(n*st.counterMultiplier()) * (st.w.Power + st.w.Toughness), true
}

// #6665: Leyline of Abundance's "{6}{G}{G}: Put a +1/+1 counter on each
// creature you control" declared only that it answers with a pump, and
// was offered in 3 seat-games and used in none. It now declares
// `team_counters: 1` (Purpose.TeamCounters), and under the same switch
// it is worth the counters it puts: one per creature the bot controls
// that can have counters, times its counter doublers, at the same
// weights. With no such creature it is worth less than passing.

// teamCountersPutValue prices a row of the bot's own that puts +1/+1
// counters on each creature it controls, and whether row is such a row.
func (p *Policy) teamCountersPutValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceTeamCounters || src == nil || row == nil || row.Purpose == nil || row.Purpose.TeamCounters <= 0 || src.Controller != st.me {
		return 0, false
	}
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller == st.me && isCreature(b) && !b.CantHaveCounters {
			n++
		}
	}
	if n == 0 {
		return idleCounterDoubling, true
	}
	return float64(n*row.Purpose.TeamCounters*st.counterMultiplier()) * (st.w.Power + st.w.Toughness), true
}

// teamPlusOneCounters is the +1/+1 counters on the creatures the bot
// controls.
func (st *state) teamPlusOneCounters() int {
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller == st.me && isCreature(b) && !b.CantHaveCounters {
			n += b.Counters["+1/+1"]
		}
	}
	return n
}

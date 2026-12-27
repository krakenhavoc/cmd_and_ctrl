package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// counter_wary_rock.go is #8681's Config.CounterHoldCastsRock: a mana rock
// before a counter-wary hold's pass.
//
// WaryOfOpenCounters (counter_wary.go) holds a key spell for a later turn
// and passes when no bait clears the bar. idleRock (rocknow.go) casts a
// rock with mana that would go unused, but only when nothing else on offer
// clears LeftoverThreshold, and the held key spell does. So the pass ended
// the turn with the rock in hand: in bot216's 24 four-seat games, 4 of the
// 14 such passes had one. Seed 21600105, round 8, postcombat main: three
// lands and Arcane Signet open, Butcher of Malakir held (+6.81), Orzhov
// Signet uncast, four mana unused.
//
// The hold is a bet on next turn, and a rock cast with this turn's idle
// mana makes next turn's cast cheaper. So in the last main phase of the
// bot's turn (st.leftover), when the decision is the hold's pass, the
// window's key spells are left out of the prices idleRock reads, which then
// picks the rock as it would with nothing else on offer: the one that makes
// the most mana. A key spell castable at instant speed keeps its price, so
// idleRock still keeps its mana open (idle_rock_waits.go), as it does for
// held removal. An earlier main phase is left alone: the postcombat main
// may still spend that mana (seed 21600207, round 11).

// counterHoldPass is the reason the counter-wary pass carries.
const counterHoldPass = " for a later turn, "

// counterHoldRock returns the cast of an idle rock in place of d, the
// counter-wary rule's pass, in the last main phase of the bot's turn.
func (p *Policy) counterHoldRock(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.CounterHoldCastsRock || !st.leftover || !st.sorcerySpeed || len(st.generalVals) != len(moves) {
		return d, false
	}
	if d.Index != aiseat.Decline && (d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindPass) {
		return d, false
	}
	if !strings.HasPrefix(d.Reason, "hold ") || !strings.Contains(d.Reason, counterHoldPass) {
		return d, false
	}
	vals := make([]float64, len(moves))
	copy(vals, st.generalVals)
	for i := range moves {
		if p.instantSpeed(st, moves[i]) {
			// idleRock keeps its mana (idle_rock_waits.go).
			continue
		}
		if _, _, _, key := st.counterKeySpell(moves[i], vals[i]); key {
			// It waits with the held spell.
			vals[i] = 0
		}
	}
	i := p.idleRock(st, moves, vals)
	if i < 0 {
		return d, false
	}
	return aiseat.Decision{Index: i, Reason: fmt.Sprintf("cast idle mana source before the hold: %s (%s)", moves[i].Label, d.Reason)}, true
}

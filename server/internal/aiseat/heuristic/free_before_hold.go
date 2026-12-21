package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// free_before_hold.go is Config.FreeBeforeHold (#7060): a loyalty
// ability is activated before a hold turns the bot's own main phase into
// a pass.
//
// Four rewrites keep mana up in the bot's main phase by passing: holdUp
// (`hold up: …`), the plan's held remainder (`plan: held …`), the held
// flash creature or removal (`hold for an opponent's turn: …`) and the
// held end-step draw (`hold for the end step before my turn: …`). None
// asked whether another move spends none of that mana. A loyalty ability
// costs no mana and can only be activated at sorcery speed (CR 606.3), so
// the pass threw that turn's activation away: in #3615's judged16 round
// Elspeth, Sun's Champion's +1 went unused on ten turns beside a held
// Archivist of Oghma or Sphinx's Revelation, and 23 abilities in 21
// windows in all (Sorin, Lord Windgrace, Ugin, Karn, Tezzeret).
//
// So when the decision is one of those passes, the best loyalty ability
// on offer that charges no mana and is priced above PassThreshold is
// made first. The next window decides again, so the hold is kept.
// Activations with no mana cost that sacrifice or tap a permanent
// (Commander's Sphere, a Treasure) are left out: what they spend may be
// the held mana.
//
// Off (the baseline and the arena's `heuristic-nofreebeforehold`) the
// pass stands, as before.

// holdPassReasons are the reason prefixes of the passes the four
// rewrites make.
var holdPassReasons = []string{
	"hold up: ",
	"plan: held ",
	"hold for an opponent's turn: ",
	"hold for the end step before my turn: ",
}

// heldPass reports whether d is a pass one of the hold rewrites made.
func heldPass(moves []legal.Move, d aiseat.Decision) bool {
	if d.Index != aiseat.Decline && (d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindPass) {
		return false
	}
	for _, r := range holdPassReasons {
		if strings.HasPrefix(d.Reason, r) {
			return true
		}
	}
	return false
}

// loyaltyNoMana reports whether m activates a loyalty ability of a
// permanent the bot controls that charges no mana.
func (st *state) loyaltyNoMana(m legal.Move) bool {
	if m.Kind != legal.KindActivate {
		return false
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil {
		return false
	}
	if row.LoyaltyCost == nil && !row.LoyaltyCostX && (m.Cost == nil || m.Cost.Loyalty == 0) {
		return false
	}
	if row.ManaCost != "" && manaValue(row.ManaCost, 0) > 0 {
		return false
	}
	return m.Cost == nil || m.Cost.Mana == "" || manaValue(m.Cost.Mana, 0) == 0
}

// freeBeforeHold returns the loyalty ability to activate before the hold
// pass d, and true, or d and false.
func (p *Policy) freeBeforeHold(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.FreeBeforeHold || !st.sorcerySpeed || !heldPass(moves, d) {
		return d, false
	}
	vals := st.generalVals
	if len(vals) != len(moves) {
		return d, false
	}
	best := -1
	for i, m := range moves {
		if vals[i] <= p.cfg.PassThreshold || !st.loyaltyNoMana(m) {
			continue
		}
		if best < 0 || vals[i] > vals[best] {
			best = i
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s before the hold (+%.2f); %s", moves[best].Label, vals[best], d.Reason)}, true
}

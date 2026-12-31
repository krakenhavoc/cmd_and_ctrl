package legal

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// blight_ability_cost.go — #4684: the enumerator's half of "Blight N" as
// part of an activated ability's cost (game.AbilityCost.Blight, Gristle
// Glutton).
//
// One row per creature the seat could blight, rather than the cast
// path's one cheapest payment (blightPayment): which creature takes the
// counters is the whole price of the activation, and the policy can
// read it — a 1/1 token that dies of them, the source itself, or a big
// body that shrugs off a point. The rows come in blightPayment's order,
// a creature that survives the counters first and among those the least
// powerful, so a policy that takes the first row pays the cheapest way.
// The candidates are the engine's BlightOptionsForEffect, so a row whose
// cost blights and has nothing to blight offers no move (CR 701.68b, CR
// 118.3, #544).

// expandBlightPicks returns `rows` with every row whose cost blights
// replaced by one row per creature the seat could put the counters on.
// When no row's cost blights it returns `rows` itself: a row is a full
// ActivatedAbilityShape, and copying every row of every source on every
// enumeration was 7% of a big-board game's allocation (#10331).
func (e *enumerator) expandBlightPicks(rows []costBranchRow) []costBranchRow {
	if !slices.ContainsFunc(rows, func(r costBranchRow) bool { return r.ab.Cost.BlightX || r.ab.Cost.Blight > 0 }) {
		return rows
	}
	out := rows[:0:0]
	for _, r := range rows {
		n := r.ab.Cost.Blight
		if r.ab.Cost.BlightX {
			// S9-12: "Blight X" names one creature whatever X is (X = 0
			// accepts it too), the one the policy would hurt least; the
			// X rungs come later, off BlightXCeilingForEffect.
			if ids := e.blightCandidates(1, nil); len(ids) > 0 {
				pick := r
				pick.blight = []uuid.UUID{ids[0]}
				out = append(out, pick)
			} else {
				out = append(out, r)
			}
			continue
		}
		if n <= 0 {
			out = append(out, r)
			continue
		}
		for _, id := range e.blightCandidates(n, nil) {
			pick := r
			pick.blight = []uuid.UUID{id}
			out = append(out, pick)
		}
	}
	return out
}

// blightLabel names the creature a move blights, for the move's label:
// " (blighting Gristle Glutton)".
func blightLabel(g *game.Game, ids []uuid.UUID) string {
	if len(ids) == 0 {
		return ""
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = cardName(g, id)
	}
	return " (blighting " + strings.Join(names, ", ") + ")"
}

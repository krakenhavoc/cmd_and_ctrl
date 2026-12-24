package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// outlet_last.go is Config.OutletSacrificesLast (#7853, judged59): under
// a wipe, a sacrifice outlet sacrifices itself last.
//
// In a dying-anyway window (ADR 0126 §7, dyingAnywayEligible) every
// creature the stack is about to destroy is a free sacrifice, the outlet
// among them. An outlet whose cost is "Sacrifice a creature" can pick
// itself, and that pick ends the window: nothing else can be sacrificed,
// so the activations the other doomed creatures would have bought are
// lost with it. The price did not see that. With equal prices the
// enumerator's order broke the tie, and the outlet came first: under its
// own The Night of the Doctor, Viscera Seer scried off itself while
// Skeleton Pirate and Cordial Vampire died to the chapter for nothing
// (seed 7990305); under Fumigate it went before Zulaport Cutthroat,
// Pitiless Plunderer and a Vampire Demon (seed 7990303).
//
// With the switch on, the move that sacrifices an outlet to itself is
// priced just under the cheapest other doomed sacrifice the same row
// offers in the window, so every other doomed creature goes first and
// the outlet goes last. With no other doomed fodder on offer its price is
// unchanged.

// outletLastMargin is how far under the cheapest other doomed sacrifice
// the outlet's own is priced: a tiebreak, not a price.
const outletLastMargin = 0.01

// outletLast reports the price of moves[i] when it sacrifices its own
// source to its own row while the same row offers another doomed
// sacrifice, and why.
func (p *Policy) outletLast(st *state, moves []legal.Move, i int, v float64) (float64, string, bool) {
	if !p.cfg.OutletSacrificesLast || moves[i].Kind != legal.KindActivate {
		return 0, "", false
	}
	ap := decode[activateParams](moves[i].Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me || !slices.Contains(ap.SacrificeIDs, ap.SourceCardID) {
		return 0, "", false
	}
	if row := activatedRow(src, ap.AbilityIndex); row == nil || row.SacrificeSelf {
		return 0, "", false
	}
	if !p.dyingAnywayEligible(st, moves[i]) {
		return 0, "", false
	}
	low, found := 0.0, false
	for j := range moves {
		if j == i || moves[j].Kind != legal.KindActivate {
			continue
		}
		bj := decode[activateParams](moves[j].Params)
		if bj.SourceCardID != ap.SourceCardID || bj.AbilityIndex != ap.AbilityIndex ||
			len(bj.SacrificeIDs) == 0 || slices.Contains(bj.SacrificeIDs, ap.SourceCardID) {
			continue
		}
		if !p.dyingAnywayEligible(st, moves[j]) {
			continue
		}
		vj, _ := p.valueOf(st, moves[j])
		if !found || vj < low {
			low, found = vj, true
		}
	}
	if !found || v < low {
		return 0, "", false
	}
	return low - outletLastMargin, ", the outlet goes last", true
}

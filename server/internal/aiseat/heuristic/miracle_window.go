package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// miracle_window.go is Config.MiracleWindowCloses (#7970): a miracle
// cast is made in the window that offers it, or never.
//
// A miracle cast is offered while the card's miracle trigger resolves,
// and the bot's pass ends it (CR 702.94a). #6700's closesBeforeMain let
// go of one by its alternative-cost key, "miracle", but the miracle a
// permanent grants (Aminatou, Veil Piercer: "each enchantment card in
// your hand has miracle") is keyed "granted-miracle", so the
// wait-for-the-main-phase gate held it and the card stayed in hand at
// its full cost. Separately, the hold rewrites (free_before_hold.go's
// holdPassReasons) pass to keep an instant for an opponent's turn, and
// that pass throws away a miracle cast on offer beside it.
//
// judged64 (#3615): the dsc-miracle-worker seat was offered 18 miracle
// casts in 24 games and took 3. 11 waited for the main phase (Cramped
// Vents for {B} with Kalonian Hydra across the table, Fate Unraveler
// for {B}, Soaring Lightbringer for {W}), 3 were dropped by a hold
// (Soaring Lightbringer for {W} beside a held Stroke of Midnight with
// five mana up), and 1 was priced below passing.
//
// So with the switch on, a granted miracle closes before the main phase
// like a printed one, and when a hold's pass would end the window the
// best miracle cast priced above PassThreshold is made instead. The
// held card stays in hand, and the next window decides the hold again.
//
// Off (the baseline and the arena's
// `heuristic-without:MiracleWindowCloses`) both are as before.

// miracleCast reports whether m casts a card for a miracle cost, printed
// or granted (game/miracle.go's AltCostKeyGrantedMiracle).
func miracleCast(m legal.Move) bool {
	if m.Kind != legal.KindCast {
		return false
	}
	switch decode[castParams](m.Params).AlternativeCost {
	case "miracle", "granted-miracle":
		return true
	}
	return false
}

// miracleClosesBeforeMain reports whether m is a miracle cast the main
// phase will not offer: a printed one always (#6700), a granted one with
// the switch on.
func (p *Policy) miracleClosesBeforeMain(m legal.Move) bool {
	if m.Kind != legal.KindCast {
		return false
	}
	ac := decode[castParams](m.Params).AlternativeCost
	return ac == "miracle" || (p.cfg.MiracleWindowCloses && ac == "granted-miracle")
}

// miracleBeforeHold returns the miracle cast to make in place of the
// hold pass d, and true, or d and false.
func (p *Policy) miracleBeforeHold(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.MiracleWindowCloses || !heldPass(moves, d) {
		return d, false
	}
	vals := st.generalVals
	if len(vals) != len(moves) {
		return d, false
	}
	best := -1
	for i, m := range moves {
		if vals[i] <= p.cfg.PassThreshold || !miracleCast(m) {
			continue
		}
		if best < 0 || vals[i] > vals[best] {
			best = i
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s before the hold: its window closes (+%.2f); %s", moves[best].Label, vals[best], d.Reason)}, true
}

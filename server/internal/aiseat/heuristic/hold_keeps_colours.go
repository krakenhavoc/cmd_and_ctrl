package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// hold_keeps_colours.go is #7061's Config.HoldKeepsColours: holdUp's
// check that this turn's line leaves a held card payable reads the
// line's payment the way the engine makes it.
//
// lineLeaves walks the line as the plan's mana model does everywhere:
// where the auto-tapper's order ties it assumes the worst and spends the
// unit the held card's colours need. That is right for a line the bot
// does not shape, but the cast's payment is shaped: KeepManaSources
// locks a held instant's colours out of the auto-tapper (keep_mana.go),
// and the auto-tapper itself keeps the colours the hand asks for. So in
// judged16's `6c66a097-1352` Sol Ring read as paid with the Swamp, which
// left Mortify one black short, and the bot passed with Sol Ring in a
// hand of eight and discarded it at cleanup: an Island paid it, and its
// {C}{C} paid Mortify's generic mana. The same read held Sol Ring,
// Thought Vessel and the Signets and Talismans in five more windows.
//
// With the switch on, a line the worst-case walk refuses is tried once
// more with the held card's coloured symbols set aside first: the line
// is paid from the rest, each member's mana added as it resolves (a rock
// enters untapped and taps at once), and the held card's generic mana is
// paid last from what is left.

// lineLeavesKeeping reports whether the casts in line, paid in order
// from base without the units hc's coloured symbols take, leave hc
// payable after them.
func lineLeavesKeeping(base []manaUnit, line []*planCandidate, hc *planCandidate) bool {
	units, ok := payMana(append([]manaUnit(nil), base...), manaCost{colored: hc.cost.colored, admits: hc.cost.admits}, nil)
	if !ok {
		return false
	}
	for _, c := range line {
		if units, ok = payMana(units, c.cost, nil); !ok {
			return false
		}
		for _, a := range c.adds {
			units = addSource(units, a, nil)
		}
	}
	if hc.cost.generic == 0 {
		return true
	}
	_, ok = payMana(units, manaCost{generic: hc.cost.generic, admits: hc.cost.admits}, nil)
	return ok
}

// holdLineLeaves is lineLeaves, with HoldKeepsColours the keep-aware
// read as well.
func (p *Policy) holdLineLeaves(base []manaUnit, line []*planCandidate, hc *planCandidate) bool {
	if lineLeaves(base, line, hc) {
		return true
	}
	return p.cfg.HoldKeepsColours && p.cfg.KeepManaSources && lineLeavesKeeping(base, line, hc)
}

// The second half, rockBeforeHold: a hold that passes the turn's last
// main phase casts first a mana rock the cleanup would discard, when the
// rock's own mana keeps the hold payable.
//
// idleRock (rocknow.go) casts a late rock with mana nothing else wants,
// but a hold is decided before it: flashToEndStep turned the line's one
// cast, a flash creature, into a pass, and holdUp a line that cast a rock
// into a pass for Mortify. With more cards in hand than the maximum hand
// size the pass then fed the rock to the cleanup's discard (judged16's
// `a58aa8da-1147`: Thought Vessel with Archivist of Oghma held, Island
// and Shipwreck Marsh to pay for it and Glacial Fortress and the Vessel
// for the Archivist). The rock is spent either way, so with the switch
// on, when the decision is a pass in that window and the cleanup would
// discard a late rock on offer, the rock is cast if the untapped mana
// less its cost, plus what it makes at once, still pays the dearest held
// card (and holdUp's whole reserve, when the pass is its hold). The hold
// is decided again in the next window, with the rock's mana counted.

// holdUpMana reads the mana holdUp reserved from its decision's reason.
func holdUpMana(reason string) int {
	var n int
	if _, err := fmt.Sscanf(reason, "hold up: %d mana", &n); err != nil {
		return 0
	}
	return n
}

// Config.RockBeforeAnyHold drops the cleanup condition for a pass one
// of the hold rewrites made (heldPass): a late rock whose own mana keeps
// the held card payable costs the hold nothing, and cast now it makes
// mana from the next turn on, where held in hand it makes none. In
// judged17's `judged-306ddbea-988-s0` the bot passed with "hold for an
// opponent's turn: Ulamog's Nullifier" and Talisman of Indulgence in a
// hand under its maximum size, seven sources untapped: the Talisman
// costs two, adds one back, and the six left still pay the Nullifier.
// That pass was in its first main phase, so such a pass is read in
// either main phase: a rock changes nothing in the combat between them,
// and the mana a held trick needs is kept as the held card's is.

// rockBeforeHold returns the rock to cast in place of the pass d.
func (p *Policy) rockBeforeHold(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.HoldKeepsColours || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindPass || len(st.generalVals) != len(moves) {
		return d, false
	}
	anyHold := p.cfg.RockBeforeAnyHold && heldPass(moves, d)
	if !st.leftover && !anyHold {
		return d, false
	}
	keep := holdUpMana(d.Reason)
	for i := range moves {
		if st.generalVals[i] > p.cfg.LeftoverThreshold && p.instantSpeed(st, moves[i]) {
			keep = max(keep, st.moveManaCost(moves[i]))
		}
	}
	best := -1
	for i := range moves {
		m := moves[i]
		if !p.holdRock(st, m, anyHold) || (!anyHold && !p.cleanupDiscards(st, m)) || !p.holdRockLeaves(st, m, keep) {
			continue
		}
		if (anyHold || p.cfg.CleanupRockKeepsHold) && (p.cfg.CleanupRockKeepsHold || !p.cleanupDiscards(st, m)) &&
			!p.rockKeepsHoldColours(st, moves, i) {
			// #8505 (rock_hold_cleanup.go): a rock the cleanup would
			// discard keeps the held cards' colours too.
			continue
		}
		if best < 0 || repeatableMana(st.castSource(decode[castParams](m.Params).InstanceID)) >
			repeatableMana(st.castSource(decode[castParams](moves[best].Params).InstanceID)) {
			best = i
		}
	}
	if best < 0 {
		return d, false
	}
	why := "discarded at cleanup otherwise"
	if anyHold && !p.cleanupDiscards(st, moves[best]) {
		why = "its mana keeps the hold"
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("mana rock before the hold, %s (%s)", why, d.Reason)}, true
}

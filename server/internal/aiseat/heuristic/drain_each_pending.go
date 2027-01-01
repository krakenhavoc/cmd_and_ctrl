package heuristic

import (
	"slices"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_each_pending.go is Config.DrainTargetCountsEach (#10379).
//
// data180's pendingDrainsAt counts the bot's own targeted drains already
// aimed at a seat, so a batch of Blood Artist triggers moves on once the
// seat is dead. It did not count the each-opponent drains in the same
// batch. Seed 19410801, round 5: a Wrath of God killed nineteen
// creatures under the bot's Blood Artist and Syr Konrad. Eighteen
// Konrad pings ("1 damage to each opponent") were in the batch, and
// eighteen of nineteen Blood Artist drains still picked the seat on 18,
// "closest to dead". The pings killed it, all eighteen of those drains
// were countered on resolution (CR 608.2b), and the seat on 24 lived
// on 5.
//
// An each-opponent drain reaches every opponent whatever order the
// batch is put in, so it is life that seat loses before or beside the
// targeted drain: the target drain past it is wasted either way.

// pendingEachDrains is the life the bot's own untargeted each-opponent
// drain items take from every opponent: each triggered item on the
// stack or in the pending trigger batch with no player target, whose
// source declares an each-opponent death drain, at that row's amount
// (or its token-only amount, tokenDeathEach).
func (st *state) pendingEachDrains(cfg Config) int {
	if !cfg.DrainTargetCountsEach {
		return 0
	}
	n := 0
	items := st.view.StackItems
	pending := st.view.PendingTriggers
	for i := range len(items) + len(pending) {
		var it *protocol.StackItemView
		if i < len(items) {
			it = &items[i]
		} else {
			it = &pending[i-len(items)]
		}
		if it.Controller != st.me || it.Kind != "triggered" ||
			slices.ContainsFunc(it.Targets, func(r protocol.TargetRefView) bool { return r.Kind == "player" }) {
			continue
		}
		src := st.bf[it.SourceCardID]
		if src == nil {
			src = st.departedSource(cfg, it.SourceCardID)
		}
		amt := 0
		for _, r := range deathDrainRows(src) {
			if r.target == 0 {
				amt = max(amt, r.each)
			}
		}
		n += max(amt, tokenDeathEach(src))
	}
	return n
}

// tokenDeathEach is the most life each opponent loses on one firing of
// a death_payoff row of c that only a token pays, as declared
// (TokenDeathLoseLifeEachOpponent, #10411). deathDrainRows leaves such a
// row out, so the death counts don't charge it for a nontoken's death;
// a fired item of one is a token's, and it drains every opponent.
//
// Seed 19711100, round 11: two Nadier's Nightblade and two Vindictive
// Vampire items beside two Falkenrath Noble drains counted 2 of their 4
// points, and both drains went at the seat on 4 that the four killed.
func tokenDeathEach(c *protocol.CardView) int {
	if c == nil || c.Unimplemented {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if pp := r.Purpose; r.Kind == "triggered" && pp != nil && pp.DeathPayoff {
			n = max(n, pp.TokenDeathLoseLifeEachOpponent)
		}
	}
	return n
}

// pickedSeatAlreadyDrained reports whether a single-player pick is an
// opponent that the bot's own drains on the stack or in the trigger
// batch already take to 0 or less: seed 19410407 aimed three Sanguinary
// Priest pings at a seat on 3 beside four Cruel Celebrant drains, and
// all three were countered.
func (st *state) pickedSeatAlreadyDrained(cfg Config, targets []targetRef) bool {
	if !cfg.DrainTargetCountsEach || len(targets) != 1 || targets[0].Kind != "player" {
		return false
	}
	id := targets[0].ID
	if id == st.me || st.mate(id) {
		return false
	}
	e := st.evals[id]
	return e != nil && !e.Eliminated && e.Life-st.pendingDrainsAt(cfg, id)-st.pendingPingsAt(cfg, id) <= 0
}

// pendingPingsAt is the damage the bot's own "N damage to any target"
// trigger items (one whose source declares no targeted drain, so
// pendingDrainsAt doesn't count it) already aimed at seat deal it, read
// from the item's label: Sanguinary Priest's batch-mates.
func (st *state) pendingPingsAt(cfg Config, seat string) int {
	n := 0
	items := st.view.StackItems
	pending := st.view.PendingTriggers
	for i := range len(items) + len(pending) {
		var it *protocol.StackItemView
		if i < len(items) {
			it = &items[i]
		} else {
			it = &pending[i-len(items)]
		}
		if it.Controller != st.me || it.Kind != "triggered" || len(it.Targets) != 1 ||
			it.Targets[0].Kind != "player" || it.Targets[0].ID != seat {
			continue
		}
		src := st.bf[it.SourceCardID]
		if src == nil {
			src = st.departedSource(cfg, it.SourceCardID)
		}
		if slices.ContainsFunc(deathDrainRows(src), func(r drainRow) bool { return r.target > 0 }) {
			continue
		}
		l := it.Label
		if i := strings.Index(l, "\u2014 "); i >= 0 {
			l = l[i+len("\u2014 "):]
		}
		if m := plainDamageLabel.FindStringSubmatch(strings.ToLower(strings.TrimSpace(l))); m != nil {
			if d, err := strconv.Atoi(m[1]); err == nil {
				n += d
			}
		}
	}
	return n
}

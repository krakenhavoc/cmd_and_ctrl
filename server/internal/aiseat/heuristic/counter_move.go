package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_move.go is #7150's Config.PriceCounterMoves: a {T} row that takes
// a +1/+1 counter off its source and puts one on another creature of the
// bot's is priced by the counters that end up on the board.
//
// Benevolent Hydra's "{T}, Remove a +1/+1 counter from this creature: Put a
// +1/+1 counter on another target creature you control" had the flat
// ActivateBase whatever it pointed at, less the counter and a blocker, so it
// never cleared the bar (-0.85). In judged-74f7d0ea-983-s3 it passed over
// Primordial Hydra: Benevolent Hydra's own static puts two counters there for
// the one it gives up, and Primordial Hydra doubles its counters in the bot's
// next upkeep, so one counter becomes four.
//
// With the switch on, each counter the target ends up with is worth
// Weights.Power + Weights.Toughness, in place of ActivateBase and the flat
// price of a pick of the bot's own. The counter given up and the tap are
// charged where they always were (costValue, tapCreatureCost,
// tapKeepExtra), so a plain move of one counter gains nothing.
//
// It is priced with nothing on the stack, and only where waiting buys
// little: when the tap is free (tapIsFree), or, for a target that doubles
// its counters in the bot's next upkeep, once the bot's own combat is over.
// #5083's arena (source_counter.go) lost games by tapping early for a
// counter the bot could have one window later. The +1 static and the
// doubling are read off their row labels: neither has a declared purpose.

// counterMoveLabel is the effect of a row this file prices.
const counterMoveLabel = "put a +1/+1 counter on another target creature you control"

// counterMoveValue is the price above for row aimed by cp, false when the
// Config, the row or the window does not give one.
func (p *Policy) counterMoveValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, cp activateParams) (float64, bool) {
	if !p.cfg.PriceCounterMoves || src == nil || row == nil || src.Controller != st.me || len(st.stack) > 0 ||
		!row.TapCost || !row.CounterCostSelf || row.CounterCostKind != "+1/+1" || len(cp.Targets) != 1 ||
		!strings.HasSuffix(strings.TrimSuffix(strings.ToLower(row.Label), "."), counterMoveLabel) {
		return 0, false
	}
	target := st.bf[cp.Targets[0].ID]
	if target == nil || target.Controller != st.me || !isCreature(target) {
		return 0, false
	}
	doubles := doublesOwnCountersAtUpkeep(target)
	afterCombat := st.myTurn && (st.step == "postcombat_main" || st.step == "end")
	if !st.tapIsFree() && !(doubles && afterCombat) {
		return 0, false
	}
	if target.CantHaveCounters {
		return idleCounterDoubling, true
	}
	m := st.counterMultiplier()
	n := (1 + st.extraCountersOn(target)) * m
	if doubles {
		// The doubling puts as many again, and those are counters put on
		// it too: at least one extra for each +1 static is left out.
		n *= 2
	}
	return float64(n) * (st.w.Power + st.w.Toughness), true
}

// extraCountersOn is how many more +1/+1 counters the bot's "that many plus
// one" statics (Benevolent Hydra, Conclave Mentor, Hardened Scales) put on
// its creature c each time it gets some. c's own static is left out: some
// reach only other creatures.
func (st *state) extraCountersOn(c *protocol.CardView) int {
	n := 0
	for _, b := range st.bfCards() {
		id := b.InstanceID
		if b.Controller != st.me || id == c.InstanceID || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			if r := &b.AbilityRows[i]; r.Kind == "static" && r.Label == "+1 +1/+1 counter" {
				n++
			}
		}
	}
	return n
}

// doublesOwnCountersAtUpkeep reports whether c doubles its own +1/+1
// counters in its controller's upkeep (Primordial Hydra, Ascendant Acolyte).
// A landfall or attack doubling says so in its label or words it another
// way, and does not match.
func doublesOwnCountersAtUpkeep(c *protocol.CardView) bool {
	if c.Unimplemented {
		return false
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" {
			continue
		}
		switch strings.ToLower(r.Label) {
		case "double its +1/+1 counters", "double the number of +1/+1 counters on this creature":
			return true
		}
	}
	return false
}

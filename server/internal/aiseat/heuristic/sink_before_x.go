package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// sink_before_x.go is Config.SinkBeforeXSpell (data114, #3615): a mana
// sink worth more than an X spell goes before it.
//
// SinkManaLast (mana_sink.go) takes a repeatable mana sink only when no
// other move clears its bar, so the sink spends what the casts leave. An
// X spell leaves nothing: the move on offer is its largest X, and it
// takes every source the bot has. In data114's four-seat games two sinks
// lost their turn that way:
//
//   - 11401000, turn 10: Bristly Bill's "{3}{G}{G}: Double the number of
//     +1/+1 counters on each creature you control" was the window's top
//     move at +55.10 with seven sources open. Stonecoil Serpent for X=8
//     (+15.16) was taken instead, spent all seven, and the doubling never
//     came.
//   - 11401002, turn 10: Deepfathom Skulker's "{3}{C}: Target creature
//     can't be blocked this turn" on Benthic Anomaly (+27.10) lost to
//     Aggressive Biomancy for X=5 (+6.40), which spent 12 of 14 sources.
//
// With the switch, in the bot's own turn, when the window's take is a
// cast with X of 1 or more, priced below the best sink, and its payment
// leaves the sink unpayable while the sink is payable now
// (takeSpendsWaiting's test), the take waits and the sink goes. The X
// spell is still on offer in the next window, for the X that is left.
// A cast with no X is left alone: it leaves its change for the sink, which
// is what SinkManaLast is for.

// takeSpendsSinkForX reports whether take, an X cast priced takeVal,
// would spend the mana of sink, a mana sink priced sinkVal above it.
func (p *Policy) takeSpendsSinkForX(st *state, moves []legal.Move, take int, takeVal float64, sink int, sinkVal float64) bool {
	if !p.cfg.SinkBeforeXSpell || !st.myTurn || take < 0 || sink < 0 || take >= len(moves) || sink >= len(moves) {
		return false
	}
	m := moves[take]
	if m.Kind != legal.KindCast || decode[castParams](m.Params).XValue <= 0 {
		return false
	}
	return p.takeSpendsWaiting(st, moves, take, takeVal, sink, sinkVal)
}

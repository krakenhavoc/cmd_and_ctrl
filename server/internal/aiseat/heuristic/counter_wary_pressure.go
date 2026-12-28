package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_wary_pressure.go is bot287's Config.CounterWaryWipeUnderPressure
// (#9870): a wipe the board in front of the bot is beating it with does
// not wait a turn for a counter.
//
// #7978's counter play-around (counter_wary.go, ADR 0246) holds a key
// spell into likely counter mana when its value a turn later,
// counterWaitShare·v·(1 − r·counterWaitRiskShare), beats its value now,
// (1 − r)·v. That later value assumes the spell is worth as much next
// turn. A wipe facing a board that swings for most of the bot's life is
// not: the board gets its attack first. On seed 28700302 seat 0
// (selesnya-tokens) held Austere Command at +33.13 on rounds 7 and 8,
// casting Flowering of the White Tree and Anointed Procession as "bait"
// into a 61% counter risk, against an Edgar Markov board of 17
// creatures and 35 power at 25 life. The Vampires killed the table on
// round 9 with the wipe still in hand.
//
// So, for a cast that declares a sweep, the later value is scaled by the
// same pressure share #8130's wipe reserve keeps (wipe_reserve_pressure.go):
// min(1, 2·(1 − P/life)), floored at zero, where P is the power of the
// opposing creatures the sweep removes whole. A board threatening less
// than half the bot's life leaves the wait test as it was; one that
// threatens all of it leaves nothing to wait for, so the wipe is cast,
// counter or not. A spell that is no sweep is unchanged, and so is the
// bait: a cheaper cast still goes first when both are payable this turn.
// Off, the arena's `heuristic-without:CounterWaryWipeUnderPressure`.

// counterWipePressure is the share of a key spell's value a turn later
// that the wait test keeps under CounterWaryWipeUnderPressure: the wipe
// reserve's pressure share for a cast that declares a sweep, and 1 for
// anything else or with the switch off.
func (p *Policy) counterWipePressure(st *state, card *protocol.CardView, cp castParams) float64 {
	if !p.cfg.CounterWaryWipeUnderPressure || card == nil {
		return 1
	}
	sweeps := castPurpose(card, cp).sweeps
	if len(sweeps) == 0 {
		return 1
	}
	var spares map[string]bool
	if p.cfg.CountSweeps {
		sweeps, spares = st.countedSweeps(sweeps, cp.Targets)
	}
	cfg := p.cfg
	// The share is the reserve's, read whether or not the reserve itself
	// is on: this switch is its own.
	cfg.WipeReserveUnderPressure = true
	return st.wipeReserveShare(cfg, sweeps, cp.XValue, spares)
}

// counterWaitUnderPressure is the wait test's (later, wait) with the
// later value scaled by counterWipePressure.
func (p *Policy) counterWaitUnderPressure(st *state, card *protocol.CardView, cp castParams, now, later float64, wait bool) (float64, bool) {
	s := p.counterWipePressure(st, card, cp)
	if s >= 1 {
		return later, wait
	}
	later *= s
	return later, later > now
}

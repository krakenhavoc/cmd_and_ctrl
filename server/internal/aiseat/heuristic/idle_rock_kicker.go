package heuristic

import (
	"encoding/json"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_rock_kicker.go is #8016's Config.IdleRockPaysKicker: idleRock
// (rocknow.go) takes a mana rock whose kicker is the mana it makes.
//
// Everflowing Chalice ("Multikicker {2}. This artifact enters with a
// charge counter on it for each time it was kicked") makes mana only
// when kicked (#7811, cast_counter_mana.go). Once the seat's deficit is
// closed every kick count is priced the same, below passing, and the
// idle-rock rule is what casts a late rock with mana that would go
// unused. It never took Chalice: the unkicked cast makes no mana, and a
// kicked cast carries `optional_costs`, which nonManaCastKeys lists, so
// costsOnlyManaAndTaps read multikicker {2} as a cost that is not mana.
// data77's games offered Chalice 201 times and cast it in none, with the
// mana passed unused in the last main phase (seeds 7777107 and 7777105).
//
// With the switch on, a cast whose only cost past mana and taps is
// optional costs that are themselves mana only (a kicker or multikicker
// offer that declares nothing but its mana half) is leftover-eligible
// for the idle-rock rule, under leftoverEligible's other vetoes. A
// kicker that costs life, energy, a sacrifice, a discard, a gift or
// anything else on the wire keeps the normal bar.

// idleRockKickEligible reports whether m, a cast of card c, is
// leftoverEligible once its mana-only optional costs are read as mana.
func (p *Policy) idleRockKickEligible(st *state, c *protocol.CardView, m legal.Move) bool {
	if !p.cfg.IdleRockPaysKicker || m.Kind != legal.KindCast || c == nil {
		return false
	}
	cp := decode[castParams](m.Params)
	if len(cp.OptionalCosts) == 0 {
		return false
	}
	for _, idx := range cp.OptionalCosts {
		if idx < 0 || idx >= len(c.OptionalCosts) || !manaOnlyKicker(c.OptionalCosts[idx]) {
			return false
		}
	}
	stripped, ok := withoutParam(m, "optional_costs")
	if !ok {
		return false
	}
	return p.leftoverEligible(st, stripped)
}

// manaOnlyKickerKeys are the fields of an optional-cost offer that say
// nothing beyond its mana half (protocol.OptionalCostView).
var manaOnlyKickerKeys = map[string]bool{
	"index": true, "key": true, "label": true, "exclusive_group": true,
	"mana_cost": true, "max_times": true, "x_min": true, "opens_flash": true,
}

// manaOnlyKicker reports whether oc is a kicker or multikicker whose
// only cost is its mana: every other field of the offer is empty.
func manaOnlyKicker(oc protocol.OptionalCostView) bool {
	if oc.ManaCost == "" || (oc.Key != "kicker" && oc.Key != "multikicker") {
		return false
	}
	raw, err := json.Marshal(oc)
	if err != nil {
		return false
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return false
	}
	for k := range obj {
		if !manaOnlyKickerKeys[k] {
			return false
		}
	}
	return true
}

// withoutParam is m with the params key removed, false when its params
// do not read as an object.
func withoutParam(m legal.Move, key string) (legal.Move, bool) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(m.Params, &obj); err != nil {
		return m, false
	}
	delete(obj, key)
	raw, err := json.Marshal(obj)
	if err != nil {
		return m, false
	}
	m.Params = raw
	return m, true
}

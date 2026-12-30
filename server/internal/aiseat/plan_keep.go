package aiseat

import (
	"encoding/json"
	"maps"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// plan_keep.go is the runner's half of Decision.KeepPrices (#8821): a
// policy that has just chosen a cast knows what it means to cast after it,
// and says which sources that needs.
//
// The locks a move carries are made while the moves are enumerated, from
// prices the policy gave before it saw them (ManaKeeper). Changing them
// afterwards is still the enumerator's work: it is asked for this one
// card's moves again with the new prices, so a lock is kept only while the
// cast stays affordable without the source, as for every other cast.

// repaid is move mv with its locked sources chosen by prices, and the
// card its spare mana may float for (Decision.FloatFor, own-pool #10161),
// or mv itself when there are neither, or when the enumerator no longer
// offers the same cast.
func (r *Runner) repaid(mv legal.Move, opts legal.Options, prices map[string]float64, floatFor string) legal.Move {
	next, _ := uuid.Parse(floatFor)
	if (len(prices) == 0 && next == uuid.Nil) || mv.Kind != legal.KindCast {
		return mv
	}
	opts.Source = mv.Source
	if len(prices) > 0 {
		opts.KeepManaSources = func(_ legal.ManaKeepCast, c legal.TargetCandidate) float64 {
			return prices[c.ID.String()]
		}
	}
	opts.FloatSpareFor = next
	again := r.enumerate(func() []legal.Move { return legal.EnumerateForWithOptions(r.room.Game, r.seat, opts) })
	for i := range again {
		if sameCastBesidesLocks(mv, again[i]) {
			return again[i]
		}
	}
	return mv
}

// sameCastBesidesLocks reports whether two moves are one cast, announced
// alike, that differ at most in the sources the auto-tapper leaves alone.
func sameCastBesidesLocks(a, b legal.Move) bool {
	if a.Kind != b.Kind || a.Type != b.Type || a.Player != b.Player || a.Source != b.Source {
		return false
	}
	var pa, pb map[string]json.RawMessage
	if json.Unmarshal(a.Params, &pa) != nil || json.Unmarshal(b.Params, &pb) != nil {
		return false
	}
	for _, k := range []string{"locked_sources", "float_for"} {
		delete(pa, k)
		delete(pb, k)
	}
	return maps.EqualFunc(pa, pb, func(x, y json.RawMessage) bool { return string(x) == string(y) })
}

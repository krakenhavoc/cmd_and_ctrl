package game

import "sort"

// counter_statics.go — a counter that drives layered effects (S82 GAP10
// seam S10-13, ADR 0236, #6479).
//
// Wrath of Sod: "Put a manabond counter on all creatures. (They lose all
// other abilities and become lands with '{T}: Add one mana of this card's
// color.')" The effect belongs to the counter, not to the card that put it
// there (a sorcery, long gone) and not to the permanent's own abilities, so
// a "loses all abilities" effect does not end it. It applies to whatever
// permanent has such a counter, for as long as it has one, the way a
// keyword counter's ability does (CR 122.1b, CR 613.7c).
//
// A counter kind's effects are filed in the catalog under a synthetic key,
// CounterKey(kind) ("counter:manabond"), exactly as a token's abilities are
// filed under "token:<slug>" and a grant's under its grant key: the card
// side writes them as ordinary StaticAbility values and the layer pass
// gathers them through the CatalogStaticAbilities hook it already reads. No
// hook and no Game field is added, so the closure census does not move. Each
// effect applies to the permanent bearing the counter (AppliesTo reads
// target == source) at the counter kind's CR 613.7c timestamp: the last time
// one was put on it (Card.CounterStampedAt, as for keyword counters).

// CounterKey is the catalog key a counter kind's own effects file under.
func CounterKey(kind string) string { return "counter:" + kind }

// counterStaticsOf is the effects a counter kind carries, or nil.
func counterStaticsOf(kind string) []StaticAbility {
	if CatalogStaticAbilities == nil || kind == "" {
		return nil
	}
	return CatalogStaticAbilities(CounterKey(kind))
}

// HasCounterStatics reports whether a counter kind carries effects of its
// own (counter_statics.go).
func HasCounterStatics(kind string) bool { return len(counterStaticsOf(kind)) > 0 }

// counterStaticEffectsOf is the continuous effects the counters on a
// permanent carry, kinds in name order.
func counterStaticEffectsOf(src *Card) []ContinuousEffect {
	if len(src.Counters) == 0 || CatalogStaticAbilities == nil {
		return nil
	}
	var kinds []string
	for kind, n := range src.Counters {
		if n > 0 && HasCounterStatics(kind) {
			kinds = append(kinds, kind)
		}
	}
	if len(kinds) == 0 {
		return nil
	}
	sort.Strings(kinds)
	var out []ContinuousEffect
	for _, kind := range kinds {
		ts := src.keywordCounterTimestamp(kind)
		for _, ab := range counterStaticsOf(kind) {
			out = append(out, staticContinuousEffect{ability: ab, source: src, timestamp: ts, live: true})
		}
	}
	return out
}

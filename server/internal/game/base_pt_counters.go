package game

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// base_pt_counters.go — base power and base toughness counters (Two by
// Four, a Mystery Booster 2 playtest card, #5465): "Put a base power 4
// counter on target creature."
//
// The Comprehensive Rules define no such counter. The card's rulings
// (2024-11-08) do: the counter sets the creature's base power (or base
// toughness) to the number, overriding effects that set it before the
// counter was put on, and an effect that sets it after the counter was put
// on overrides the counter. That is a layer-7b set (CR 613.4b: "Effects
// that set power and/or toughness to a specific number or value are
// applied. Effects that refer to the base power and/or toughness of a
// creature apply in this layer.") ordered by the moment the counter was put
// on. The pumps and the +1/+1 and -1/-1 counters of layer 7c apply on top
// of it (CR 613.4c).
//
// The moment is the keyword counters' stamp (Card.CounterStampedAt,
// keyword_counters.go): written as a counter of the kind is put on,
// renewed by each later one, dropped with the kind's last counter. A
// counter is not an ability, so a "loses all abilities" does not switch it
// off, and the effect is re-gathered from the counters on every layer
// pass: removing the counter ends it. An unstamped counter (a fixture that
// writes Counters directly) is ordered at the permanent's own timestamp.
//
// The kind is spelled as printed, "base power N" or "base toughness N",
// one more key in the free-form Counters map: the snapshot's shape is
// unchanged.

// BasePowerCounter and BaseToughnessCounter are the counter kinds that
// set a creature's base power or base toughness to n.
func BasePowerCounter(n int) string     { return "base power " + strconv.Itoa(n) }
func BaseToughnessCounter(n int) string { return "base toughness " + strconv.Itoa(n) }

// basePTCounter parses a base power or base toughness counter kind: which
// of the two it sets and to what.
func basePTCounter(kind string) (toughness bool, n int, ok bool) {
	rest, found := strings.CutPrefix(kind, "base power ")
	if !found {
		if rest, found = strings.CutPrefix(kind, "base toughness "); !found {
			return false, 0, false
		}
		toughness = true
	}
	n, err := strconv.Atoi(rest)
	if err != nil || n < 0 {
		return false, 0, false
	}
	return toughness, n, true
}

// IsBasePTCounter reports whether `kind` is a base power or base
// toughness counter.
func IsBasePTCounter(kind string) bool {
	_, _, ok := basePTCounter(kind)
	return ok
}

// basePTCounterEffect is one base power or base toughness counter kind on
// one permanent, as a layer-7b set.
type basePTCounterEffect struct {
	target    uuid.UUID
	toughness bool
	n         int
	timestamp int64
}

func (e basePTCounterEffect) Layer() (Layer, SubLayer) { return Layer7PT, SubLayer7B_Set }
func (e basePTCounterEffect) Timestamp() int64         { return e.timestamp }
func (e basePTCounterEffect) AppliesTo(target *Card, _ *Game) bool {
	return target != nil && target.InstanceID == e.target
}
func (e basePTCounterEffect) Apply(c *Characteristic, _ *Card, _ *Game) {
	if e.toughness {
		c.Toughness = e.n
	} else {
		c.Power = e.n
	}
}
func (e basePTCounterEffect) RemovesAbilities() bool      { return false }
func (e basePTCounterEffect) ContinuesAfterRemoval() bool { return false }

// basePTCounterEffectsLocked is the layer pass's source list for base
// power and base toughness counters: one effect per kind per permanent.
//
// Caller must hold g.mu in write mode (the layer pass does).
func (g *Game) basePTCounterEffectsLocked() []ContinuousEffect {
	if g.Battlefield == nil {
		return nil
	}
	var out []ContinuousEffect
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if len(c.Counters) == 0 {
			continue
		}
		for _, kind := range sortedCounterKinds(c.Counters) {
			toughness, n, ok := basePTCounter(kind)
			if !ok || c.Counters[kind] <= 0 {
				continue
			}
			out = append(out, basePTCounterEffect{
				target:    c.InstanceID,
				toughness: toughness,
				n:         n,
				timestamp: c.keywordCounterTimestamp(kind),
			})
		}
	}
	return out
}

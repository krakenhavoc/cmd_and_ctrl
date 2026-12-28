package game

import (
	"math"

	"github.com/google/uuid"
)

// primeval_counters.go — the primeval counter (Mystery Booster 2's
// Muraganda Eldrazi, S82 GAP8b, #6479): "A creature with a primeval
// counter loses all abilities and can't gain abilities."
//
// The counter is in no Comprehensive Rules edition C2 pins; the card's
// reminder text is the rule. It is built from the two CR 613.1f pieces the
// engine already has, the way keyword counters are (keyword_counters.go):
//
//   - LOSES ALL ABILITIES: one layer-6 ability-removing continuous effect
//     per creature that carries the counter (primevalCounterEffect). It has
//     no source permanent, so CR 613.6's silencing never touches it (a
//     counter is not an ability of the permanent it sits on), and as a
//     removal it goes before every effect whose source it silences
//     (orderRemovalsBeforeTheirVictimsLocked), so the creature's own
//     layer-6 and layer-7 statics stop applying to anything.
//   - CAN'T GAIN ABILITIES: stripPrimevalLocked, run after every layer-6
//     effect (and again after the bucket's borrow step), empties the
//     creature's keyword, grant and borrow lists whatever their timestamp —
//     the "can't have" shape of cant_have.go applied to every ability, so no
//     grant of any timestamp and no keyword counter puts one back.
//
// "A creature with": the rule applies while the permanent is a creature,
// read in layer 6 after the type-changing effects of layer 4 (CR 613.1d).
// Counters leave with the permanent (CR 122.2), so nothing is read off the
// battlefield.

// CounterPrimeval is the primeval counter.
const CounterPrimeval = "primeval"

// hasPrimevalCreatureRule reports whether the permanent is a creature
// with a primeval counter on it, as the layer pass has it now.
func hasPrimevalCreatureRule(c *Card) bool {
	return c != nil && c.Counters[CounterPrimeval] > 0 && hasCardType(c, "creature")
}

// primevalCounterEffect is the "loses all abilities" half, as a CR 613.1f
// layer-6 removal at the permanent's own timestamp. The timestamp only
// orders it against other layer-6 effects, and the strip after the bucket
// makes that order moot for every grant.
type primevalCounterEffect struct {
	target    uuid.UUID
	timestamp int64
}

func (e primevalCounterEffect) Layer() (Layer, SubLayer) { return Layer6Ability, 0 }
func (e primevalCounterEffect) Timestamp() int64         { return e.timestamp }
func (e primevalCounterEffect) AppliesTo(target *Card, _ *Game) bool {
	return target != nil && target.InstanceID == e.target && hasPrimevalCreatureRule(target)
}

// Apply adds nothing: the engine empties the lists for a removal before it
// calls Apply (RemovesAbilities).
func (e primevalCounterEffect) Apply(*Characteristic, *Card, *Game) {}
func (e primevalCounterEffect) RemovesAbilities() bool              { return true }
func (e primevalCounterEffect) ContinuesAfterRemoval() bool         { return false }

// primevalCounterEffectsLocked is the layer pass's source list for primeval
// counters: one removal per battlefield permanent that carries one.
//
// Caller must hold g.mu in write mode (the layer pass does).
func (g *Game) primevalCounterEffectsLocked() []ContinuousEffect {
	if g.Battlefield == nil {
		return nil
	}
	var out []ContinuousEffect
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Counters[CounterPrimeval] <= 0 {
			continue
		}
		out = append(out, primevalCounterEffect{target: c.InstanceID, timestamp: c.layerTimestamp()})
	}
	return out
}

// stripPrimevalLocked is the "can't gain abilities" half: every creature
// with a primeval counter ends the layer-6 bucket with no keyword, no
// granted bundle and no borrowed row, however late the effect that gave it
// one. Idempotent; run once before the bucket's borrow step and once after
// the whole bucket.
//
// Caller must hold g.mu in write mode (the layer pass does).
func (g *Game) stripPrimevalLocked() {
	if g.Battlefield == nil {
		return
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		ch := c.effective
		if ch == nil || !hasPrimevalCreatureRule(c) {
			continue
		}
		ch.Abilities = nil
		ch.GrantedAbilities = nil
		ch.BorrowedAbilities = nil
		ch.ManaAbilitiesKept = false
		ch.AbilitiesRemoved = true
		// "Can't gain abilities": later than any grant (#9402).
		ch.AbilitiesRemovedAt = math.MaxInt64
		dropSelfAttackTargetRestrictions(ch, c)
	}
}

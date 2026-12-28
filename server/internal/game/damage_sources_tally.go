package game

import (
	"slices"

	"github.com/google/uuid"
)

// damage_sources_tally.go — "N or more sources you controlled dealt
// damage this turn" (Case of the Burning Masks, #4469).
//
// The count is of source OBJECTS: a permanent that deals damage several
// times without changing zones is one source, however many times it dealt
// damage, while the same card after a zone change is a new object (CR
// 400.7) and counts again. Each source is read with the controller it had
// as it dealt the damage, so a source that later dies or changes control
// still counts for the player who controlled it then (CR 608.2h).
//
// Each record also adds up what the source dealt, for "a source you
// controlled dealt 5 or more damage this turn" (Dragon Cultist, #9722).

// DamageSourceRecord is one source object that dealt damage this turn.
type DamageSourceRecord struct {
	// Controller is who controlled the source as it dealt the damage.
	Controller uuid.UUID `json:"controller"`
	// Source names the object by instance ID and ObjectEpoch.
	Source ObjectRef `json:"source"`
	// Amount is all the damage the source dealt this turn under that
	// controller. Additive: absent in an older snapshot, which reads as
	// none.
	Amount int `json:"amount,omitempty"`
}

// recordDamageSourceLocked notes the source of the EventDealDamage `ev`,
// once per object and controller, and adds up its damage. A source the engine
// cannot find is not recorded, which errs weaker. Caller must hold g.mu.
func (g *Game) recordDamageSourceLocked(ev Event) {
	if ev.Source == uuid.Nil {
		return
	}
	controller, epoch := ev.Actor, 0
	c := g.findCardByIDLocked(ev.Source)
	if c != nil {
		epoch = c.ObjectEpoch
	}
	// Damage an ability deals is dealt by the object the ability came from,
	// which may be gone, or back as a new object (CR 113.7a, CR 400.7).
	if r := g.resolving; r != nil && !r.hasCard && r.item != nil && r.item.SourceCardID == ev.Source {
		if ref, ok := g.SourceObjectForEffect(r.item); ok && ref.Epoch != epoch {
			epoch = ref.Epoch
			if controller == uuid.Nil && findBattlefieldCard(g, ev.Source) != nil {
				controller = r.item.Controller
			}
		}
	}
	if controller == uuid.Nil && c != nil {
		controller = c.Controller
	}
	if controller == uuid.Nil {
		if lki := g.damageSourceLKILocked(ev.Source); lki != nil {
			controller = lki.Controller
		}
	}
	if controller == uuid.Nil {
		return
	}
	rec := DamageSourceRecord{Controller: controller, Source: ObjectRef{ID: ev.Source, Epoch: epoch}, Amount: max(ev.Amount, 0)}
	i := slices.IndexFunc(g.TurnTally.DamageSources, func(r DamageSourceRecord) bool {
		return r.Controller == rec.Controller && r.Source == rec.Source
	})
	if i < 0 {
		g.TurnTally.DamageSources = append(g.TurnTally.DamageSources, rec)
		return
	}
	g.TurnTally.DamageSources[i].Amount += rec.Amount
}

// DamageSourcesDealtThisTurnForEffect is how many distinct source objects
// `controller` controlled as they dealt damage this turn. Caller must hold
// g.mu (an effect resolving does).
func (g *Game) DamageSourcesDealtThisTurnForEffect(controller uuid.UUID) int {
	n := 0
	for _, r := range g.TurnTally.DamageSources {
		if r.Controller == controller {
			n++
		}
	}
	return n
}

// SourceDealtAtLeastThisTurnForEffect reports whether one source object
// dealt `n` or more damage in all this turn while `controller` controlled it.
// Caller must hold g.mu.
func (g *Game) SourceDealtAtLeastThisTurnForEffect(controller uuid.UUID, n int) bool {
	for _, r := range g.TurnTally.DamageSources {
		if r.Controller == controller && r.Amount >= n {
			return true
		}
	}
	return false
}

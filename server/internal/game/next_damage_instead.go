package game

import (
	"fmt"

	"github.com/google/uuid"
)

// next_damage_instead.go — "The next time damage would be dealt to target
// creature this turn, destroy that creature instead" (Kill-Suit Cultist,
// S82). A one-shot CR 614.1a replacement on one pinned permanent, lasting
// until the turn ends (CR 514.2) or the permanent leaves (CR 400.7): the
// damage is never dealt, and the registered body Then is the replacing
// event, owed through the follow-up queue a prevention shield uses and run
// as the damage instance ends (its recipient is the event's target, read
// by the body as it still is).
//
// It is NOT a prevention effect (CR 615.1a), so "damage can't be
// prevented" does not stop it (CR 615.12 applies to prevention effects
// only), and nothing is announced as prevented (CR 615.13). "The next
// time" is one instance of damage (CR 615.8's reading, as the next-damage
// shields spend it): several sources dealing damage to it at once are one
// replacement, and the body runs once.

// ModNextDamageInstead is "the next time damage would be dealt to
// <Affected> this turn, <Then> instead". Reads Then, SpentBatch and
// SpentInstance; the permanent is the record's Affected. Scope ScopeNone.
const ModNextDamageInstead ModKind = "nextDamageInstead"

// NextDamageInsteadThisTurnForEffect registers the replacement on the
// permanent `target` for the rest of the turn. `controller` is the
// effect's "you" and the body's controller. Reports whether a record was
// written: nothing for a target that is not a permanent on the
// battlefield or a body that is not registered.
//
// Caller must hold g.mu (write).
func (g *Game) NextDamageInsteadThisTurnForEffect(sourceID, controller, target uuid.UUID, then BodyRef, label string) bool {
	if target == uuid.Nil || then.key == "" || !KnownEffectBody(then.key) {
		return false
	}
	affected := g.PinnedObjectsLocked(target)
	if len(affected) == 0 {
		return false
	}
	if label == "" {
		label = "the next damage is replaced"
	}
	m := Mod{Kind: ModNextDamageInstead, Then: then.key}
	return g.appendScopedEffectLocked(sourceID, affected, ScopeNone, controller, []Mod{m},
		g.PinnedTo(g.UntilEndOfTurnDuration(), target), label, timeNowUnixNano())
}

// nextDamageInsteadModProblem is registration's and restore's check on
// the kind: a registered body and nothing it does not read. "" when sound.
func nextDamageInsteadModProblem(m Mod) string {
	switch {
	case m.Then == "" || !KnownEffectBody(m.Then):
		return fmt.Sprintf("nextDamageInstead names body %q, which is not registered", m.Then)
	case m.Amount != 0 || m.Player != uuid.Nil || len(m.Objects) != 0 || len(m.To) != 0 || m.ThenPer != "":
		return "a nextDamageInstead replacement carries a field it does not read"
	}
	return ""
}

// nextDamageInsteadAppliesLocked is the kind's AppliesTo: 1 or more damage
// (CR 120.8) to the pinned permanent while it is still that object, and
// the record not spent by an earlier instance.
//
// Caller must hold g.mu.
func nextDamageInsteadAppliesLocked(g *Game, e ScopedEffect, m Mod, ev *ReplacementEvent) bool {
	return ev.Kind == RepEventDamage && !ev.Canceled && ev.DamageAmount > 0 &&
		nextShieldOpenToLocked(g, m, ev) && scopedAffectsLiveObjectLocked(g, e, ev.DamageTarget)
}

// applyNextDamageInsteadLocked is the kind's Replace: the damage is not
// dealt, the record is spent by this instance, and Then is owed with the
// amount the event carried.
//
// Caller must hold g.mu (write).
func (g *Game) applyNextDamageInsteadLocked(e ScopedEffect, mod int, m Mod, ev *ReplacementEvent) {
	damage := ev.DamageAmount
	ev.Cancel()
	if m.SpentBatch == 0 && m.SpentInstance == 0 {
		g.markNextShieldSpentLocked(e.Seq, mod, g.currentEventBatchLocked(), ev.DamageInstance)
	}
	g.queuePreventionFollowUpLocked(e, m, ev, damage, damage)
}

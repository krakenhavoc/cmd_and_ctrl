package game

import (
	"fmt"

	"github.com/google/uuid"
)

// set_damage.go — "if any source would deal 1 or more damage to a
// permanent or player this turn, it deals 2 damage to that permanent or
// player instead" (Equal Treatment, S82). A sibling of ModAddDamage
// (add_damage.go) and ModMultiplyDamage (ADR 0108 §3): a CR 614.1a
// replacement ("instead") that lasts until the turn ends (CR 514.2),
// with the multiplier's closed vocabulary for "which sources" and "to
// what", read as the damage would be dealt (CR 611.2c). Where those two
// grow the amount, this one sets it: 3 becomes 2 and 1 becomes 2.
//
// Its own kind rather than a flag on the adder, so an older binary
// refuses a table holding one instead of adding to the damage. Two
// records setting the amount to the same number commute (the second
// changes nothing), so no CR 616 order is asked between them; beside an
// adder, a multiplier or a prevention shield the affected player orders
// them (CR 616.1). A 0-damage event is no damage at all (CR 120.8), so
// there is nothing to set.

// ModSetDamage is "if <source> would deal 1 or more damage [to
// <recipient>] this turn, it deals N damage instead" (CR 614.1a). Reads
// Amount (N, at least 1), Sources, Recipients, Player and CombatOnly.
// Scope ScopeGame.
const ModSetDamage ModKind = "setDamage"

// DamageSetting is the queue-side description of a ModSetDamage record.
type DamageSetting struct {
	// EffectSource is the card whose ability made the effect; Controller
	// is its "you".
	EffectSource uuid.UUID
	Controller   uuid.UUID

	// Amount is the N the damage becomes.
	Amount int

	// Sources is "a source you control" and the rest; Recipients is "to
	// what", with Player for "that player and their permanents". Empty
	// is any.
	Sources    DamageSources
	Recipients DamageRecipients
	Player     uuid.UUID

	// CombatOnly is "would deal combat damage".
	CombatOnly bool

	// Label is the record's label.
	Label string
}

// SetDamageForEffect registers the setting for the rest of the turn.
// Reports whether a record was written: nothing is registered for an
// amount below 1, a vocabulary value this binary does not know, or a
// player-scoped recipient with no player.
//
// Caller must hold g.mu (write) — every caller is a resolving effect.
func (g *Game) SetDamageForEffect(d DamageSetting) bool {
	m := Mod{
		Kind:       ModSetDamage,
		Amount:     d.Amount,
		Sources:    d.Sources,
		Recipients: d.Recipients,
		Player:     d.Player,
		CombatOnly: d.CombatOnly,
	}
	if setDamageModProblem(m) != "" {
		return false
	}
	label := d.Label
	if label == "" {
		label = "damage set"
	}
	return g.RegisterScopedRuleEffectForEffect(d.EffectSource, ScopeGame, d.Controller, []Mod{m}, g.UntilEndOfTurnDuration(), label)
}

// setDamageModProblem is registration's (and restore's) check on the
// kind's parameters. "" when the mod is sound. multiplyDamageModProblem
// sends a setDamage mod here.
func setDamageModProblem(m Mod) string {
	switch {
	case m.Kind != ModSetDamage:
		return fmt.Sprintf("mod %q is not setDamage", m.Kind)
	case m.Amount < 1:
		return fmt.Sprintf("a setDamage effect needs an amount of at least 1, got %d", m.Amount)
	case !m.Sources.Known():
		return fmt.Sprintf("damage sources %q", m.Sources)
	case !m.Recipients.Known():
		return fmt.Sprintf("damage recipients %q", m.Recipients)
	case m.NoncombatOnly:
		return "a setDamage effect carries a noncombat-only flag it does not read"
	case len(m.Objects) != 0:
		return "a setDamage effect names a source object, which it does not read"
	case m.Next:
		return "a setDamage effect carries a \"next time\" it does not read"
	case (m.Recipients == DamageRecipientsPlayerAndTheirPermanents) != (m.Player != uuid.Nil):
		return "a setDamage effect names a player exactly when its recipients are that player and their permanents"
	case len(m.Queries) != 0:
		return "a setDamage effect carries a property recheck it does not read"
	case m.Then != "":
		return "a setDamage effect carries a follow-up it does not read"
	}
	return ""
}

// setDamageAppliesLocked is the kind's AppliesTo: "1 or more damage"
// (CR 120.8: 0 damage is no damage).
//
// Caller must hold g.mu.
func (g *Game) setDamageAppliesLocked(e ScopedEffect, m Mod, ev *ReplacementEvent) bool {
	if ev.Kind != RepEventDamage || ev.DamageAmount <= 0 || m.Amount < 1 {
		return false
	}
	if m.CombatOnly && !ev.IsCombatDamage {
		return false
	}
	if !g.damageSourcesMatchLocked(e, m.Sources, ev) {
		return false
	}
	return g.damageRecipientsMatchLocked(e, m, ev.DamageTarget)
}

// applySetDamageLocked is the kind's Replace: N damage instead, dealt
// by the same source to the same permanent or player.
func applySetDamageLocked(m Mod, ev *ReplacementEvent) {
	ev.DamageAmount = m.Amount
}

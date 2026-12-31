package game

import (
	"testing"

	"github.com/google/uuid"
)

// #10403: damage a step names the recipients of doesn't mark the item as
// damaging an unnamed permanent, and records who is hit.
func TestEmitDamageToNamesItsRecipients(t *testing.T) {
	var a triggerAccess
	a.emits = map[EventKind]bool{}
	hit := uuid.New()
	a.emitDamageTo([]uuid.UUID{hit})
	if a.permanentDamage {
		t.Error("damage to a named permanent marked the item as damaging any permanent")
	}
	if !a.emits[EventDealDamage] || len(a.damagedPermanents) != 1 || a.damagedPermanents[0] != hit {
		t.Errorf("emits %v, damaged %v: want EventDealDamage to %v", a.emits, a.damagedPermanents, hit)
	}
	if a.damageNamed {
		t.Error("damageNamed is still set after the emit")
	}
	a.emit(EventDealDamage)
	if !a.permanentDamage {
		t.Error("damage that names no recipient did not mark the item")
	}
}

// A DealtToSelfOnly row is set aside beside damage to other named
// permanents, and still asks when one of them is its own object, when
// some damage names no recipient (each creature), or when the row isn't
// on the battlefield and any permanent is hit.
func TestDealtToSelfRowReadsNamedRecipients(t *testing.T) {
	row := TriggeredAbility{Watches: []EventKind{EventDealDamage}, DamageWatch: DamageWatch{DealtToSelfOnly: true}}
	emits := map[EventKind]bool{EventDealDamage: true}
	self, other := uuid.New(), uuid.New()
	named := batchEntries{damageOnlyToPlayers: true, damagedPermanents: map[uuid.UUID]bool{other: true}}
	if !damageWatchSetAside(row, self, emits, named) {
		t.Error("asked though the damage goes only to another permanent")
	}
	named.damagedPermanents[self] = true
	if damageWatchSetAside(row, self, emits, named) {
		t.Error("set aside though the damage goes to the row's own object")
	}
	if damageWatchSetAside(row, uuid.Nil, emits, batchEntries{damageOnlyToPlayers: true, damagedPermanents: map[uuid.UUID]bool{other: true}}) {
		t.Error("set aside a row off the battlefield beside damage to a permanent")
	}
	if !damageWatchSetAside(row, uuid.Nil, emits, batchEntries{damageOnlyToPlayers: true}) {
		t.Error("asked for a row off the battlefield beside damage only to players")
	}
	if damageWatchSetAside(row, self, emits, batchEntries{damagedPermanents: map[uuid.UUID]bool{other: true}}) {
		t.Error("set aside beside damage that names no recipient")
	}
}

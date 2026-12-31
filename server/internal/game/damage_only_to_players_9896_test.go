package game

import (
	"testing"

	"github.com/google/uuid"
)

// #9896: damage emitted while a player-only damage step is read doesn't
// mark the item as damaging a permanent; damage from any other step, or
// outside a step, does.
func TestPermanentDamageIsSetOutsidePlayerDamageSteps(t *testing.T) {
	var a triggerAccess
	a.emits = map[EventKind]bool{}
	a.playerDamageStep = true
	a.emit(EventDealDamage, EventChangeLife)
	if a.permanentDamage {
		t.Fatal("a player-only damage step marked the item as damaging a permanent")
	}
	a.playerDamageStep = false
	a.emit(EventDealDamage)
	if !a.permanentDamage {
		t.Fatal("damage outside a player-only step did not mark the item")
	}
	for _, k := range []FootprintKind{FootprintDamageEachOpponent, FootprintDamageDrawer, FootprintDamageTargetPlayer} {
		if !playerDamageSteps[k] {
			t.Errorf("%s is not listed as a player-only damage step", k)
		}
	}
	if playerDamageSteps[FootprintDamageSubject] {
		t.Error("FootprintDamageSubject damages a permanent but is listed as player-only")
	}
}

// The tax batch's entries, built without reading steps, never claim the
// damage goes only to players.
func TestBatchEntriesDefaultToDamageThatMayReachAPermanent(t *testing.T) {
	row := TriggeredAbility{Watches: []EventKind{EventDealDamage}, DamageWatch: DamageWatch{DealtToSelfOnly: true}}
	emits := map[EventKind]bool{EventDealDamage: true}
	if damageWatchSetAside(row, uuid.Nil, emits, batchEntries{}) {
		t.Error("set aside on entries that don't say the damage goes only to players")
	}
	if !damageWatchSetAside(row, uuid.Nil, emits, batchEntries{damageOnlyToPlayers: true}) {
		t.Error("not set aside on a batch whose damage goes only to players")
	}
	row.Watches = append(row.Watches, EventZoneMove)
	emits[EventZoneMove] = true
	if damageWatchSetAside(row, uuid.Nil, emits, batchEntries{damageOnlyToPlayers: true}) {
		t.Error("set aside though the row also watches a zone move the batch makes")
	}
}

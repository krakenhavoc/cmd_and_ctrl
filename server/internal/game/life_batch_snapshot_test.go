package game

import (
	"testing"

	"github.com/google/uuid"
)

// A restored game never hands out the damage instance a trigger still
// waiting for its batch names: the next damage instruction would be summed
// into that trigger's total (#9634).
func TestRestoreResumesPastAStagedTriggersDamageInstance(t *testing.T) {
	g := newActiveGame(t)
	target := uuid.New()
	inst := g.nextDamageInstanceLocked()
	ev := Event{Seq: 1, Kind: EventDealDamage, Target: target, Amount: 2, Batch: 1, DamageInstance: inst}
	g.Events = append(g.Events, ev)
	g.stagedBatchTriggers = []stagedBatchTrigger{{Event: ev, Source: uuid.New(), Key: "k", Group: "g"}}

	// The life record of the instance covers it as well (#4389). Without
	// it the staged trigger alone must.
	g.damageInstanceLives = nil

	_, r := roundTrip(t, g)
	if len(r.stagedBatchTriggers) != 1 || r.stagedBatchTriggers[0].Event.DamageInstance != inst {
		t.Fatalf("staged triggers %+v, want one naming instance %d", r.stagedBatchTriggers, inst)
	}
	if next := r.nextDamageInstanceLocked(); next <= inst {
		t.Errorf("the next damage instance is %d, want past the staged trigger's %d", next, inst)
	}
}

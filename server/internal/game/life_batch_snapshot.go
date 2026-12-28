package game

import (
	"maps"

	"github.com/google/uuid"
)

// life_batch_snapshot.go — the AtBatchEnd triggers still waiting for
// their batch, and the life lost in it, across a restart (#9634).
//
// The two are empty whenever a player has priority. They are not while a
// prompt holds the CR 704.3 boundary (runStateChecksLocked's holds): a
// spell that dealt damage and then asks a question has staged "whenever ~
// is dealt damage" and not yet settled it. A restore point can be written
// there, so they are part of it.

// stagedBatchTriggerSnapshot is one stagedBatchTrigger.
//
// Event.DamageInstance is never serialised, and a damage ability totals the
// events that share it, so the instance and the logged events that belong
// to it travel beside the event. Without them two separate damage
// instructions would come back as one sum for each.
type stagedBatchTriggerSnapshot struct {
	Event  Event     `json:"event"`
	Source uuid.UUID `json:"source"`
	Key    string    `json:"key"`
	Group  string    `json:"group,omitempty"`

	DamageInstance DamageInstance `json:"damageInstance,omitempty"`
	// DamageEvents are the Seqs of the logged events of that instance
	// that name the staged event's target or its source.
	DamageEvents []uint64 `json:"damageEvents,omitempty"`
}

// batchLifeLostSnapshot is batchLifeLossTotals.
type batchLifeLostSnapshot struct {
	Batch uint64            `json:"batch"`
	Lost  map[uuid.UUID]int `json:"lost"`
}

func snapshotStagedBatchTriggers(in []stagedBatchTrigger, log []Event) []stagedBatchTriggerSnapshot {
	if len(in) == 0 {
		return nil
	}
	out := make([]stagedBatchTriggerSnapshot, 0, len(in))
	for _, s := range in {
		rec := stagedBatchTriggerSnapshot{
			Event:          s.Event,
			Source:         s.Source,
			Key:            s.Key,
			Group:          s.Group,
			DamageInstance: s.Event.DamageInstance,
		}
		if rec.DamageInstance != 0 {
			for i := len(log) - 1; i >= 0 && log[i].Batch >= s.Event.Batch; i-- {
				if log[i].DamageInstance == rec.DamageInstance &&
					(log[i].Target == s.Event.Target || log[i].Source == s.Event.Source) {
					rec.DamageEvents = append(rec.DamageEvents, log[i].Seq)
				}
			}
		}
		out = append(out, rec)
	}
	return out
}

// restoreStagedBatchTriggers rebuilds the list and puts the damage instance
// back on the logged events it totals. `log` is the restored game's own copy.
func restoreStagedBatchTriggers(in []stagedBatchTriggerSnapshot, log []Event) []stagedBatchTrigger {
	if len(in) == 0 {
		return nil
	}
	out := make([]stagedBatchTrigger, 0, len(in))
	for _, rec := range in {
		ev := rec.Event
		ev.DamageInstance = rec.DamageInstance
		if len(rec.DamageEvents) > 0 {
			named := make(map[uint64]bool, len(rec.DamageEvents))
			for _, seq := range rec.DamageEvents {
				named[seq] = true
			}
			for i := range log {
				if named[log[i].Seq] {
					log[i].DamageInstance = rec.DamageInstance
				}
			}
		}
		out = append(out, stagedBatchTrigger{Event: ev, Source: rec.Source, Key: rec.Key, Group: rec.Group})
	}
	return out
}

// maxStagedDamageInstance is the largest damage instance a staged trigger
// names, so a restored game never hands the same number out again.
func maxStagedDamageInstance(in []stagedBatchTrigger) uint64 {
	var n uint64
	for _, s := range in {
		n = max(n, uint64(s.Event.DamageInstance))
	}
	return n
}

func snapshotBatchLifeLost(in batchLifeLossTotals) *batchLifeLostSnapshot {
	if len(in.Lost) == 0 {
		return nil
	}
	return &batchLifeLostSnapshot{Batch: in.Batch, Lost: maps.Clone(in.Lost)}
}

func restoreBatchLifeLost(in *batchLifeLostSnapshot) batchLifeLossTotals {
	if in == nil {
		return batchLifeLossTotals{}
	}
	return batchLifeLossTotals{Batch: in.Batch, Lost: maps.Clone(in.Lost)}
}

package game

import (
	"testing"

	"github.com/google/uuid"
)

// A "whenever you gain life" row is set aside only when a life total
// changing is all it watches of what the batch does, every item says
// whose life changes, and its controller's never goes up (#7820).
func TestLifeWatchSetAside(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	life := func(m map[uuid.UUID]lifeDirection) triggerAccess {
		return triggerAccess{emits: map[EventKind]bool{EventChangeLife: true}, life: m}
	}
	gain := TriggeredAbility{Watches: []EventKind{EventChangeLife}, LifeWatch: LifeWatch{YouGain: true}}
	also := TriggeredAbility{Watches: []EventKind{EventChangeLife, EventLTB}, LifeWatch: LifeWatch{YouGain: true}}
	for _, c := range []struct {
		name  string
		row   TriggeredAbility
		items []triggerAccess
		want  bool
	}{
		{"only an opponent loses", gain, []triggerAccess{life(map[uuid.UUID]lifeDirection{opp: lifeDown})}, true},
		{"I lose", gain, []triggerAccess{life(map[uuid.UUID]lifeDirection{me: lifeDown})}, true},
		{"an opponent gains", gain, []triggerAccess{life(map[uuid.UUID]lifeDirection{opp: lifeUp})}, true},
		{"I gain", gain, []triggerAccess{life(map[uuid.UUID]lifeDirection{me: lifeUp})}, false},
		{"one item of two raises mine", gain, []triggerAccess{life(map[uuid.UUID]lifeDirection{opp: lifeDown}), life(map[uuid.UUID]lifeDirection{opp: lifeDown, me: lifeUp})}, false},
		{"one item both raises and lowers mine", gain, []triggerAccess{life(map[uuid.UUID]lifeDirection{me: lifeUp | lifeDown})}, false},
		{"an item doesn't say whose", gain, []triggerAccess{life(map[uuid.UUID]lifeDirection{opp: lifeDown}), life(nil)}, false},
		{"the row declares nothing", TriggeredAbility{Watches: gain.Watches}, []triggerAccess{life(map[uuid.UUID]lifeDirection{opp: lifeDown})}, false},
		{"it also watches something the batch causes", also, []triggerAccess{life(map[uuid.UUID]lifeDirection{opp: lifeDown}), {emits: map[EventKind]bool{EventLTB: true}}}, false},
		{"it also watches something the batch doesn't", also, []triggerAccess{life(map[uuid.UUID]lifeDirection{opp: lifeDown})}, true},
	} {
		var lives batchLives
		emits := map[EventKind]bool{}
		for i := range c.items {
			lives.add(&c.items[i])
			for k := range c.items[i].emits {
				emits[k] = true
			}
		}
		if got := lifeWatchSetAside(c.row, me, emits, lives); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

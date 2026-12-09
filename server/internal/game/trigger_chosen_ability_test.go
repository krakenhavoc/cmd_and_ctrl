package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_chosen_ability_test.go — S10-18 (Trigger Happy): the refusals of
// TriggerChosenAbilityForEffect. The abilities themselves are catalog rows,
// so the triggering is tested end to end in cards/effects.
func TestTriggerChosenAbilityRefusesWhatItCannotTrigger(t *testing.T) {
	g := newActiveGame(t)
	you := g.Seats[0]
	bear := pushScopedTestCreature(g, you.ID, 2, 2)
	g.WithWriteLock(func() {
		if labels := g.TriggeredAbilityLabelsForEffect(bear); len(labels) != 0 {
			t.Errorf("a vanilla creature offers %v", labels)
		}
		if g.TriggerChosenAbilityForEffect(bear, 0, you.ID) {
			t.Error("a vanilla creature's ability 0 triggered")
		}
		if g.TriggerChosenAbilityForEffect(uuid.New(), 0, you.ID) {
			t.Error("a permanent that is not on the battlefield triggered")
		}
		if g.TriggerChosenAbilityForEffect(bear, -1, you.ID) || g.TriggerChosenAbilityForEffect(bear, 0, uuid.New()) {
			t.Error("a negative index or an unknown controller was accepted")
		}
	})
}

package game

import (
	"testing"

	"github.com/google/uuid"
)

// #8721: two items that add phases conflict unless they add the same
// thing for the same player; one that adds none conflicts with neither.
func TestPhasesConflictOnlyForDifferentAdditions(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	item := func(controller uuid.UUID, phases ...string) *triggerAccess {
		a := newTriggerAccess(controller)
		for _, p := range phases {
			if !addPhasesStep(&a, FootprintStep{Kind: FootprintAddPhases, N: 1, Phases: p}) {
				t.Fatalf("refused %q", p)
			}
		}
		return &a
	}
	moraug := "1/0:combat:extra-combat/untap-all-you-control"
	if phasesConflict(item(me, moraug), item(me, moraug)) {
		t.Error("two Moraug triggers conflict")
	}
	if phasesConflict(item(me, moraug), item(me)) {
		t.Error("Moraug beside an item that adds no phase conflicts")
	}
	for name, b := range map[string]*triggerAccess{
		"another rider":       item(me, "1/0:combat:extra-combat/untap-attackers"),
		"no rider":            item(me, "1/0:combat:"),
		"a combat and a main": item(me, "2/0:combat,main:"),
		"another player's":    item(opp, moraug),
	} {
		if !phasesConflict(item(me, moraug), b) {
			t.Errorf("Moraug beside %s: no conflict", name)
		}
	}
	if addPhasesStep(&triggerAccess{}, FootprintStep{Kind: FootprintAddPhases}) {
		t.Error("a step with no Phases was read")
	}
}

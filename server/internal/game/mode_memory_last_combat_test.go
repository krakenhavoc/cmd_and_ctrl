package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// S8-27: "choose one that wasn't chosen during your last combat"
// (ModeMemoryLastCombat). What an ability chose in its controller's combat
// phase is withheld in that player's next combat phase and no later one; an
// extra combat is a combat; a new object remembers nothing (CR 400.7).

func lastCombatScene(t *testing.T) (*Game, *ModeSpec, ModeAbility) {
	t.Helper()
	g := newActiveGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	src := Card{InstanceID: uuid.New(), Name: "Courier", TypeLine: "Creature — Human", Owner: me.ID, Controller: me.ID}
	g.Battlefield.PushTop(src)
	ms := &ModeSpec{Options: []ModeOption{{Label: "a"}, {Label: "b"}, {Label: "c"}}, Min: 1, Max: 1, NotChosen: ModeMemoryLastCombat}
	return g, ms, ModeAbilityOf(src, "Courier — choose one")
}

// beginCombat stands the game in a new combat phase of the active player,
// the way EventStepBegan for StepBeginCombat does.
func beginCombat(g *Game) {
	g.Turn.Phase, g.Turn.Step = PhaseCombat, StepBeginCombat
	g.rotateCombatAttacksLocked()
}

func TestModeMemoryLastCombatWithholdsOnlyThePreviousCombatsChoice(t *testing.T) {
	g, ms, ab := lastCombatScene(t)
	beginCombat(g)
	if used := g.modesChosenLocked(ms, ab); len(used) != 0 {
		t.Fatalf("first combat withholds %v", used)
	}
	g.recordModesChosenLocked(ms, ab, []int{0})
	if used := g.modesChosenLocked(ms, ab); len(used) != 0 {
		t.Fatalf("a choice made this combat is withheld in the same combat: %v", used)
	}
	beginCombat(g) // the next combat (an extra one, or next turn's)
	if used := g.modesChosenLocked(ms, ab); !slices.Equal(used, []int{0}) {
		t.Fatalf("second combat withholds %v, want [0]", used)
	}
	g.recordModesChosenLocked(ms, ab, []int{1})
	beginCombat(g)
	if used := g.modesChosenLocked(ms, ab); !slices.Equal(used, []int{1}) {
		t.Fatalf("third combat withholds %v, want only the second combat's [1]", used)
	}
	beginCombat(g) // a combat in which it chose nothing
	beginCombat(g)
	if used := g.modesChosenLocked(ms, ab); len(used) != 0 {
		t.Fatalf("after a combat with no choice, %v is withheld", used)
	}
}

func TestModeMemoryLastCombatRecordsNothingOutsideCombat(t *testing.T) {
	g, ms, ab := lastCombatScene(t)
	g.Turn.Phase, g.Turn.Step = PhasePrecombatMain, StepPrecombatMain
	g.recordModesChosenLocked(ms, ab, []int{2})
	beginCombat(g)
	if used := g.modesChosenLocked(ms, ab); len(used) != 0 {
		t.Fatalf("a choice outside combat is withheld: %v", used)
	}
}

func TestModeMemoryLastCombatForgetsANewObject(t *testing.T) {
	g, ms, ab := lastCombatScene(t)
	beginCombat(g)
	g.recordModesChosenLocked(ms, ab, []int{0})
	beginCombat(g)
	moved := ab
	moved.Epoch++ // the same card after a zone change is a new object
	if used := g.modesChosenLocked(ms, moved); len(used) != 0 {
		t.Fatalf("a new object remembers %v", used)
	}
}

func TestModeMemoryLastCombatSurvivesTheUndoClone(t *testing.T) {
	g, ms, ab := lastCombatScene(t)
	beginCombat(g)
	g.recordModesChosenLocked(ms, ab, []int{0})
	me := g.Seats[g.Turn.ActiveSeat]
	before := me.CombatModes // what an undo clone taken now would share
	g.recordModesChosenLocked(ms, ab, []int{1})
	if !slices.Equal(before[ObjectTallyKey(ab.Source, ab.Epoch, ab.Label)], []int{0}) {
		t.Fatal("recording wrote through a map an earlier copy holds")
	}
}

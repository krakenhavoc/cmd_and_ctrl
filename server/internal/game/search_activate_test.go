package game

import (
	"testing"

	"github.com/google/uuid"
)

// S10-17: a permanent judged as the card it becomes in a library is its
// printed self, untapped, with no counters, attacking nothing.
func TestLibraryFormOfIsTheCardInALibrary(t *testing.T) {
	defender := uuid.New()
	c := Card{
		InstanceID: uuid.New(), Name: "Rat", TypeLine: "Creature — Rat", Power: 2, Toughness: 2,
		Tapped: true, Counters: map[string]int{"+1/+1": 2}, AttackingTarget: defender,
	}
	form := libraryFormOf(c)
	if form.Tapped || len(form.Counters) != 0 || form.AttackingTarget != uuid.Nil {
		t.Fatalf("library form %+v keeps battlefield state", form)
	}
	if !c.Tapped || c.Counters["+1/+1"] != 2 || c.AttackingTarget != defender {
		t.Fatal("libraryFormOf changed the permanent it was handed")
	}
	if form.InstanceID != c.InstanceID || !form.IsCreature() {
		t.Errorf("library form %+v is not the same card", form)
	}
}

// S10-17: no search is open, so nothing may be activated while searching,
// and a while-searching activation is refused before anything is read.
func TestSearchActivationNeedsAnOpenSearch(t *testing.T) {
	g := NewGame()
	p, err := g.AddPlayer("A", []Card{NewCard("basic-filler", uuid.Nil)})
	if err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	open := g.SearchActivatableLocked(p.ID)
	ok := g.searchActivationOpenLocked(p.ID, p.Library.Cards[0], ZoneLibrary)
	g.mu.Unlock()
	if open != nil || ok {
		t.Fatalf("activations %v / open %v with no search", open, ok)
	}
	g.State = StateActive
	if err := g.ActivateWhileSearching(p.ID, uuid.New(), p.Library.Cards[0].InstanceID, 0, ActivateAbilityParams{}); err != ErrPendingChoiceNotFound {
		t.Fatalf("ActivateWhileSearching with no search: %v", err)
	}
}

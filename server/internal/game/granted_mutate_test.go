package game

import (
	"testing"

	"github.com/google/uuid"
)

// granted_mutate_test.go — S11-03 (#6479): a cast for a perpetually gained
// mutate offer is a mutating creature spell, and a stack item rebuilt without
// its announce-time clause finds mutate's target clause.

func TestGrantedMutateIsAMutatingSpellWithMutatesClause(t *testing.T) {
	want := &TargetSpec{Mode: "creature", Label: "target non-Human creature you own", Min: 1, Max: 1}
	prev := CatalogMutateTargets
	t.Cleanup(func() { CatalogMutateTargets = prev })
	CatalogMutateTargets = func() *TargetSpec { return want }

	item := &StackItem{Kind: StackItemSpell, AltCost: GrantedMutateKey, Targets: []TargetRef{{Kind: TargetCard, ID: uuid.New()}}}
	if !mutatingSpell(item) {
		t.Error("a cast for the granted mutate is not a mutating creature spell")
	}
	if got := castTargetSpecForItem("no-such-card", item); got != want {
		t.Errorf("the rebuilt clause is %+v, want mutate's", got)
	}
	plain := &StackItem{Kind: StackItemSpell, AltCost: "granted-wubrg", Targets: item.Targets}
	if mutatingSpell(plain) {
		t.Error("another granted offer made a mutating spell")
	}
	if got := castTargetSpecForItem("no-such-card", plain); got != nil {
		t.Errorf("another granted offer rewrote the clause to %+v", got)
	}
}

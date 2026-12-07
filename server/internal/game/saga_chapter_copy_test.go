package game

import (
	"testing"

	"github.com/google/uuid"
)

// saga_chapter_copy_test.go — a copy of a Saga card's chapter ability
// (saga_chapter_copy.go, S82 GAP8b, #6479); The Many Deeds of Belzenlok
// plays it in the effects tests.

// A copy of chapter N of a Saga card in a graveyard goes on the stack as
// that card's catalog row, controlled by the player who copied it, with
// the card as its source (CR 707.10, 707.10b). A chapter the card does not
// have copies nothing.
func TestCopyChapterAbilityOfACardInAGraveyard(t *testing.T) {
	const key = "test-saga-card"
	var ran []*StackItem
	effect := func(_ *Game, item *StackItem) error { ran = append(ran, item); return nil }
	withCatalogTriggerRows(t, key, []TriggeredAbility{
		{Key: "Test Saga — I", Chapter: 1, Watches: []EventKind{EventSagaChapter}, Effect: effect},
		{Key: "Test Saga — II", Chapter: 2, Watches: []EventKind{EventSagaChapter}, Effect: effect},
	})
	g := newActiveGame(t)
	me, owner := g.Seats[0], g.Seats[1]
	saga := Card{InstanceID: uuid.New(), Name: "Test Saga", TypeLine: "Enchantment — Saga", OracleID: key, Owner: owner.ID, Controller: owner.ID}
	owner.Graveyard.PushTop(saga)

	var n, none int
	g.WithWriteLock(func() {
		n = g.CopyChapterAbilityOfCardForEffect(saga, me.ID, 2)
		none = g.CopyChapterAbilityOfCardForEffect(saga, me.ID, 3)
	})
	if n != 1 || none != 0 {
		t.Fatalf("copied %d of chapter II and %d of chapter III, want 1 and 0", n, none)
	}
	if len(g.PendingTriggers) != 1 {
		t.Fatalf("%d items waiting, want the one copy", len(g.PendingTriggers))
	}
	item := g.PendingTriggers[0]
	if item.Controller != me.ID {
		t.Errorf("the copy is controlled by %v, want the player who copied it", item.Controller)
	}
	if item.SourceCardID != saga.InstanceID {
		t.Errorf("the copy's source is %v, want the Saga card", item.SourceCardID)
	}
	if item.Params.Ability == nil || item.Params.Ability.Key != key || item.Params.Ability.Name != "Test Saga — II" {
		t.Errorf("the copy names %+v, want the card's chapter II row", item.Params.Ability)
	}
	if item.Effect == nil {
		t.Fatal("the copy has no effect")
	}
	if err := item.Effect(g, item); err != nil || len(ran) != 1 {
		t.Errorf("the copy's effect ran %d times (%v)", len(ran), err)
	}
}

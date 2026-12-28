package game

import (
	"testing"

	"github.com/google/uuid"
)

// A spell in the middle of its resolution, what that resolution parked,
// and a spell that left the stack this turn all keep the clause of the
// face they were cast as (#9635). A face-down spell keeps having none.
func TestRestoredSpellItemsReadTheFaceTheyWereCastAs(t *testing.T) {
	front, back := &TargetSpec{Label: "front"}, &TargetSpec{Label: "back"}
	backModes := &ModeSpec{Min: 1, Max: 1, Options: []ModeOption{{Label: "back mode"}}}
	withCatalogTargetSpec(t, func(key string) *TargetSpec {
		return map[string]*TargetSpec{"two": front, "two#1": back}[key]
	})
	prev := CatalogModeSpec
	CatalogModeSpec = func(key string) *ModeSpec {
		return map[string]*ModeSpec{"modal#1": backModes}[key]
	}
	t.Cleanup(func() { CatalogModeSpec = prev })

	g := newActiveGame(t)
	me := g.Seats[0].ID
	spell := func(oracle string) (Card, *StackItem) {
		c := Card{InstanceID: uuid.New(), OracleID: oracle, Layout: LayoutSplit, Owner: me, Controller: me,
			Faces: []Face{{Name: "Front", TypeLine: "Instant"}, {Name: "Back", TypeLine: "Instant"}}}
		c.SetFace(1)
		it := &StackItem{ID: c.InstanceID, Kind: StackItemSpell, Controller: me, Owner: me, SourceCardID: c.InstanceID}
		return c, it
	}
	// The resolving spell's card has already gone to the graveyard, where
	// it shows both halves again.
	c, it := spell("two")
	it.targetSpec = back
	g.beginResolvingSpellLocked(it, c)
	inYard := c
	inYard.SettleImported()
	g.Seats[0].Graveyard.PushTop(inYard)
	g.pausedStepWalk = &stepWalk{item: it, path: []int{1}, key: "two#1", outer: &stepWalk{item: it, path: []int{2}, key: "two#1"}}
	g.pausedModeWalk = &modeWalk{item: it, key: "two#1"}
	g.pausedResolutionTail = &resolutionTail{item: it}

	gone, goneItem := spell("two")
	goneItem.targetSpec = back
	g.lastKnownStack = map[uuid.UUID]lastKnownSpell{gone.InstanceID: {card: gone, item: *goneItem}}

	modal, modalItem := spell("modal")
	modalItem.modeSpec, modalItem.Modes = backModes, []int{0}
	hidden, hiddenItem := spell("two")
	hidden.SetFace(0)
	hidden.FaceDown, hidden.FaceDownKind = true, FaceDownMorphed
	g.Stack.PushTop(modal)
	g.Stack.PushTop(hidden)
	g.StackMeta = map[uuid.UUID]*StackItem{modalItem.ID: modalItem, hiddenItem.ID: hiddenItem}

	_, r := roundTrip(t, g)
	for name, item := range map[string]*StackItem{
		"resolving": r.resolving.item, "step walk": r.pausedStepWalk.item, "outer step walk": r.pausedStepWalk.outer.item,
		"mode walk": r.pausedModeWalk.item, "tail": r.pausedResolutionTail.item,
	} {
		if item.targetSpec == nil || item.targetSpec.Label != "back" {
			t.Errorf("%s: clause %+v, want the back's", name, item.targetSpec)
		}
	}
	if rec := r.lastKnownStack[gone.InstanceID]; rec.item.targetSpec == nil || rec.item.targetSpec.Label != "back" {
		t.Errorf("a spell that left the stack: clause %+v, want the back's", rec.item.targetSpec)
	}
	if got := r.StackMeta[modalItem.ID].ModeLabels(); len(got) != 1 || got[0] != "back mode" {
		t.Errorf("modes %v, want the back's", got)
	}
	if r.StackMeta[hiddenItem.ID].targetSpec != nil {
		t.Error("a face-down spell got a clause")
	}
}

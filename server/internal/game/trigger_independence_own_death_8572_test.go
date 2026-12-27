package game

import (
	"testing"

	"github.com/google/uuid"
)

// ownDeathSetAside (#8572): a "When this dies" row of a permanent in play
// is set aside only for a batch that can't kill that permanent.
func TestOwnDeathSetAsideReadsOnlyWhatTheBatchWrites(t *testing.T) {
	wurm := Card{InstanceID: uuid.New(), Name: "Wurmcoil Engine", TypeLine: "Artifact Creature — Phyrexian Wurm"}
	legend := Card{InstanceID: uuid.New(), Name: "A Legend", TypeLine: "Legendary Creature — Human"}
	dies := TriggeredAbility{Watches: []EventKind{EventLTB}, Dies: true}
	enterOrDies := TriggeredAbility{Watches: []EventKind{EventETB, EventLTB}, Dies: true, OwnEntry: true}
	plain := TriggeredAbility{Watches: []EventKind{EventLTB}}
	leaves := map[EventKind]bool{EventLTB: true, EventZoneMove: true}
	leavesAndEnters := map[EventKind]bool{EventLTB: true, EventETB: true}
	other := map[uuid.UUID]bool{uuid.New(): true}
	known := batchEntries{written: other, writtenKnown: true}
	entering := batchEntries{written: other, writtenKnown: true, entries: []footprintEntry{{}}}
	for _, c := range []struct {
		name    string
		t       TriggeredAbility
		c       Card
		emits   map[EventKind]bool
		entries batchEntries
		want    bool
	}{
		{"another permanent leaves", dies, wurm, leaves, known, true},
		{"the row isn't marked Dies", plain, wurm, leaves, known, false},
		{"an item writes the permanent", dies, wurm, leaves, batchEntries{written: map[uuid.UUID]bool{wurm.InstanceID: true}, writtenKnown: true}, false},
		{"an item isn't read step by step or changes the rules", dies, wurm, leaves, batchEntries{written: other}, false},
		{"a legend while something enters", dies, legend, leavesAndEnters, entering, false},
		{"a legend while nothing enters", dies, legend, leaves, known, true},
		{"enters or dies, something else enters", enterOrDies, wurm, leavesAndEnters, entering, true},
		{"enters or dies, an unknown entry", enterOrDies, wurm, leavesAndEnters, batchEntries{written: other, writtenKnown: true, unknown: true}, false},
		{"a Dies row that also watches entering without its own-entry mark", TriggeredAbility{Watches: []EventKind{EventETB, EventLTB}, Dies: true}, wurm, leavesAndEnters, entering, false},
	} {
		if got := ownDeathSetAside(c.t, &c.c, c.emits, c.entries); got != c.want {
			t.Errorf("%s: set aside %v, want %v", c.name, got, c.want)
		}
	}
}

// finalityCountersUntouchedLocked (#8508): CR 122.1h's replacement is set
// aside only for a batch that can move no permanent with the counter.
func TestFinalityCountersUntouchedReadsWhatTheBatchWrites(t *testing.T) {
	marked := Card{InstanceID: uuid.New(), Name: "Marked", TypeLine: "Creature — Human", Counters: map[string]int{CounterFinality: 1}}
	legend := Card{InstanceID: uuid.New(), Name: "Legend", TypeLine: "Legendary Creature — Human", Counters: map[string]int{CounterFinality: 1}}
	plain := Card{InstanceID: uuid.New(), Name: "Plain", TypeLine: "Creature — Human"}
	g := &Game{Battlefield: &Zone{Kind: ZoneBattlefield, Cards: []Card{marked, plain}}}
	known := batchEntries{written: map[uuid.UUID]bool{plain.InstanceID: true}, writtenKnown: true}
	if !g.finalityCountersUntouchedLocked(known) {
		t.Error("a batch that writes only an unmarked permanent was not set aside")
	}
	if g.finalityCountersUntouchedLocked(batchEntries{written: known.written}) {
		t.Error("a batch not read step by step was set aside")
	}
	if g.finalityCountersUntouchedLocked(batchEntries{written: map[uuid.UUID]bool{marked.InstanceID: true}, writtenKnown: true}) {
		t.Error("a batch that writes the marked permanent was set aside")
	}
	g.Battlefield.Cards = []Card{legend, plain}
	if !g.finalityCountersUntouchedLocked(known) {
		t.Error("a marked legend with nothing entering was not set aside")
	}
	entering := known
	entering.entries = []footprintEntry{{}}
	if g.finalityCountersUntouchedLocked(entering) {
		t.Error("a marked legend while something enters was set aside")
	}
}

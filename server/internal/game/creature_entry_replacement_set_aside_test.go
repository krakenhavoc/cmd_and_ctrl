package game

import (
	"testing"

	"github.com/google/uuid"
)

// creature_entry_replacement_set_aside_test.go — #9896 (trig189):
// creatureEntryReplacementSetAside's edges, on hand-built batches.
func TestCreatureEntryReplacementSetAside(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	tapRow := ReplacementEffect{Watches: []EventKind{EventZoneMove}, Modification: ModifyEntersTapped(), CreatureEntriesOnly: CreatureEntriesNotYours}
	counterRow := ReplacementEffect{Watches: []EventKind{EventZoneMove}, Modification: ModifyEntersWithCounters(CounterPlusOne, 2), CreatureEntriesOnly: CreatureEntriesYours}
	treasure := footprintEntry{controller: me, nonland: true, typeLine: "Token Artifact — Treasure", token: true}
	myBear := footprintEntry{controller: me, nonland: true, typeLine: "Token Creature — Bear", token: true}
	oppBear := myBear
	oppBear.controller = opp
	oppTappedBear := oppBear
	oppTappedBear.tapped = true
	oppCard := footprintEntry{controller: opp} // a returned card: any type
	undeclared := tapRow
	undeclared.CreatureEntriesOnly = CreatureEntriesUndeclared
	twoWatches := tapRow
	twoWatches.Watches = []EventKind{EventZoneMove, EventETB}
	for _, c := range []struct {
		name        string
		r           ReplacementEffect
		entries     batchEntries
		typesChange bool
		want        bool
	}{
		{"no entries", tapRow, batchEntries{}, false, true},
		{"a Treasure under an opponent of the Sunwing", tapRow, batchEntries{entries: []footprintEntry{treasure}}, false, true},
		{"a creature under the Sunwing's controller", tapRow, batchEntries{entries: []footprintEntry{myBear}}, false, true},
		{"a creature under an opponent", tapRow, batchEntries{entries: []footprintEntry{oppBear}}, false, false},
		{"a creature under an opponent, already tapped", tapRow, batchEntries{entries: []footprintEntry{oppTappedBear}}, false, true},
		{"a tapped creature, but the row adds counters", ReplacementEffect{Watches: tapRow.Watches, Modification: ModifyEntersTappedWithCounters(CounterPlusOne, 1), CreatureEntriesOnly: CreatureEntriesNotYours}, batchEntries{entries: []footprintEntry{oppTappedBear}}, false, false},
		{"a card under an opponent", tapRow, batchEntries{entries: []footprintEntry{oppCard}}, false, false},
		{"a Treasure under an opponent, types may change", tapRow, batchEntries{entries: []footprintEntry{{controller: opp, nonland: true, typeLine: "Token Artifact — Treasure", token: true}}}, true, false},
		{"unknown entries", tapRow, batchEntries{unknown: true}, false, false},
		{"undeclared", undeclared, batchEntries{}, false, false},
		{"a second watch", twoWatches, batchEntries{}, false, false},
		{"the Beastie beside an opponent's creature", counterRow, batchEntries{entries: []footprintEntry{oppBear, oppCard}}, false, true},
		{"the Beastie beside my Treasure", counterRow, batchEntries{entries: []footprintEntry{treasure}}, false, true},
		{"the Beastie beside my creature", counterRow, batchEntries{entries: []footprintEntry{treasure, myBear}}, false, false},
	} {
		if got := creatureEntryReplacementSetAside(&c.r, me, c.entries, func() bool { return c.typesChange }); got != c.want {
			t.Errorf("%s: set aside %v, want %v", c.name, got, c.want)
		}
	}
}

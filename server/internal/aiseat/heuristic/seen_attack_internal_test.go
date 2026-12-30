package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestSeenAttackReadsNoHiddenCard is #9457's fair-play line: seat B's
// removal and flash creature are read only from its hand, only with
// KnownByYou set, and never for another seat. A library of them, and an
// unseen hand card that still carries its name and purpose, change
// nothing.
func TestSeenAttackReadsNoHiddenCard(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	b := seatB.String()
	swords := func(id string, known bool) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: "Swords to Plowshares", Owner: b, Controller: b,
			TypeLine: "Instant", ManaCost: "{W}", KnownByYou: known, TargetMode: "creature",
			Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}}}
	}
	angel := func(id string, known bool) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: "Restoration Angel", Owner: b, Controller: b,
			TypeLine: "Creature — Angel", ManaCost: "{3}{W}", Power: 3, Toughness: 4,
			Abilities: []string{"Flash", "Flying"}, KnownByYou: known}
	}
	lands := seenWipePlainsIn(b, 4)
	giant := &protocol.CardView{InstanceID: "giant", Name: "Giant", Controller: seatA.String(),
		TypeLine: "Creature — Giant", Power: 6, Toughness: 6}
	var lib []protocol.CardView
	for i := range 5 {
		lib = append(lib, swords("lib-s"+string(rune('a'+i)), true), angel("lib-a"+string(rune('a'+i)), true))
	}
	hidden := odlSeat{hand: []protocol.CardView{swords("h1", false), angel("h2", false)}, handCount: 2, library: lib, libCount: 60}
	st := odlBoard(t, p, 40, hidden, lands...)
	if got := st.withoutSeenRemovalTargets(b, []*protocol.CardView{giant}); len(got) != 1 {
		t.Fatal("an unseen or a library Swords was read as seen")
	}
	if len(st.seenFlashBlockers(b)) != 0 {
		t.Fatal("an unseen or a library flash creature was read as seen")
	}
	seen := odlSeat{hand: []protocol.CardView{swords("h1", true), angel("h2", true)}, handCount: 2, libCount: 60}
	st = odlBoard(t, p, 40, seen, lands...)
	if got := st.withoutSeenRemovalTargets(b, []*protocol.CardView{giant}); len(got) != 0 {
		t.Fatal("the seen Swords with a Plains open was not read")
	}
	bl := st.seenFlashBlockers(b)
	if len(bl) != 1 || bl[0].Controller != b || bl[0].Tapped {
		t.Fatalf("the seen Angel with four Plains open: %v", bl)
	}
	for _, other := range []string{seatA.String(), seatC.String()} {
		if len(st.seenFlashBlockers(other)) != 0 || len(st.seenRemoval(other)) != 0 {
			t.Fatalf("seat B's cards were read for %s", other)
		}
	}
}

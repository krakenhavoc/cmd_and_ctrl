package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// target_beneficial_test.go — #7854: the ordering hook is told when the
// clause it orders for declares that it helps what it picks, and nothing
// about a seat with no hook (every human's) changes.

const oracleRootcastApprenticeship = "ffe13100-99dd-41e3-82ba-eaead6fd0113"

func TestTheTargetOrderIsToldWhenAClauseIsBeneficial(t *testing.T) {
	g := newTable(t)
	seat := g.Seats[g.Turn.ActiveSeat]
	other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(seat)
	advanceTo(t, g, game.StepPrecombatMain)
	basicLands(g, seat, 4, "Forest")
	basicLands(g, seat, 1, "Mountain")
	mine := battlefieldCard(g, seat, creature("Squire", "{1}{W}", 1, 1))
	battlefieldCard(g, other, creature("Colossus", "{12}", 11, 11))
	rootcast := handCard(seat, game.Card{Name: "Rootcast Apprenticeship", TypeLine: "Sorcery", ManaCost: "{3}{G}", OracleID: oracleRootcastApprenticeship})
	boltID := handCard(seat, bolt())

	// told[source][player] is how often the hook was asked with and
	// without the flag.
	type key struct {
		src    uuid.UUID
		player bool
		flag   bool
	}
	told := map[key]int{}
	flat := legal.Options{OrderTargets: func(c legal.TargetCandidate) float64 {
		told[key{c.Source, c.Player, c.Beneficial}]++
		return 0
	}}
	ordered := legal.EnumerateForWithOptions(g, seat.ID, flat)

	// Rootcast's only creature clause (the counters) is Beneficial. Its
	// player clauses are the Squirrel, which is, and the sacrifice, which
	// is not.
	if told[key{rootcast, false, true}] == 0 || told[key{rootcast, false, false}] != 0 {
		t.Errorf("Rootcast's counters clause: asked %d times as Beneficial and %d as not", told[key{rootcast, false, true}], told[key{rootcast, false, false}])
	}
	if told[key{rootcast, true, true}] == 0 || told[key{rootcast, true, false}] == 0 {
		t.Errorf("Rootcast's player clauses: asked %d times as Beneficial and %d as not, want both", told[key{rootcast, true, true}], told[key{rootcast, true, false}])
	}
	if told[key{boltID, false, true}]+told[key{boltID, true, true}] != 0 {
		t.Error("Lightning Bolt's clause was called Beneficial")
	}

	// The flag is for the hook alone: a hook that ignores it and no hook
	// at all give the same list.
	a, err := json.Marshal(ordered)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(legal.EnumerateFor(g, seat.ID))
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Error("the enumeration without a hook differs from a flat hook's")
	}

	// And an order that reads it reaches the bot's own creature first.
	own := legal.Options{OrderTargets: func(c legal.TargetCandidate) float64 {
		if c.Beneficial && c.ID == mine {
			return 1
		}
		return 0
	}}
	moves := legal.EnumerateForWithOptions(g, seat.ID, own)
	if ids := targetIDsOf(t, moves, rootcast); len(ids) == 0 || ids[0] != mine.String() {
		t.Errorf("Rootcast's first offer starts at %v, want the seat's own %v", ids, mine)
	}
	dispatchAll(t, g, seat.ID, moves)
}

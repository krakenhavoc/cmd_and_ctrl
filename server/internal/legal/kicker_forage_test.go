package legal_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// kicker_forage_test.go — S9-12: Traverse Valley's "Kicker—Forage" is two
// kicker costs in one exclusive group. The move list offers each way of
// foraging alone and never both, and every move is a cast the engine
// accepts (#544).

func TestTraverseValleyIsOfferedForagingOneWayAtATime(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	active.Graveyard.Cards = nil
	for range 3 {
		graveyardCard(active, game.Card{Name: "Old", TypeLine: "Instant"})
	}
	battlefieldCard(g, active, game.Card{Name: "Food", TypeLine: "Token Artifact — Food"})
	spell := handCard(active, game.Card{Name: "Traverse Valley", TypeLine: "Sorcery",
		OracleID: "6fe8ffff-29bc-451f-805f-ddf599e0d76d", ManaCost: "{G}"})
	lands(g, active, "Forest", "Forest", 1)
	advanceTo(t, g, game.StepPrecombatMain)

	moves := castMovesFor(legal.EnumerateFor(g, active.ID), spell)
	seen := map[string]bool{}
	for _, m := range moves {
		var p struct {
			OptionalCosts []int `json:"optional_costs"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		seen[fmt.Sprint(p.OptionalCosts)] = true
	}
	if !seen["[]"] || !seen["[0]"] || !seen["[1]"] {
		t.Errorf("want the unkicked cast and each way of foraging; got %v", seen)
	}
	if seen["[0 1]"] {
		t.Error("both ways of foraging were offered together")
	}
	dispatchAll(t, g, active.ID, moves)
}

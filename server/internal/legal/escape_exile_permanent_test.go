package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// escape_exile_permanent_test.go — S9-12: Lunar Hatchling's "Escape—
// {4}{G}{U}, Exile a land you control, Exile five other cards from your
// graveyard" is offered with a land on exile_permanent_ids and five cards
// on alt_cost_ids, and the move is one the engine accepts (#544).

func TestLunarHatchlingEscapeNamesALandToExile(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	active.Graveyard.Cards = nil
	for range 5 {
		graveyardCard(active, game.Card{Name: "Fuel", TypeLine: "Sorcery", ManaCost: "{1}"})
	}
	hatch := graveyardCard(active, game.Card{Name: "Lunar Hatchling", TypeLine: "Creature — Alien Beast",
		OracleID: "cb2c8ea9-c125-4742-a562-b693254152e5", ManaCost: "{4}{G}{U}"})
	lands(g, active, "Forest", "Forest", 4)
	lands(g, active, "Island", "Island", 3)
	advanceTo(t, g, game.StepPrecombatMain)

	var escapes []legal.Move
	for _, m := range castMovesFor(legal.EnumerateFor(g, active.ID), hatch) {
		var p struct {
			AlternativeCost   string   `json:"alternative_cost"`
			AltCostIDs        []string `json:"alt_cost_ids"`
			ExilePermanentIDs []string `json:"exile_permanent_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil || p.AlternativeCost != "escape" {
			continue
		}
		if len(p.AltCostIDs) != 5 || len(p.ExilePermanentIDs) != 1 {
			t.Errorf("escape move pays %d graveyard cards and %d permanents, want 5 and 1", len(p.AltCostIDs), len(p.ExilePermanentIDs))
		}
		escapes = append(escapes, m)
	}
	if len(escapes) == 0 {
		t.Fatal("no escape move was offered")
	}
	dispatchAll(t, g, active.ID, escapes)
}

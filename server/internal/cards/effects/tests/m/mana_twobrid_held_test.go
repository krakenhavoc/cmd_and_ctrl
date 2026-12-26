package testsm

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mana_twobrid_held_test.go — tap66 (#8566). A two-mana hybrid pip
// ({2/R}, CR 107.4e) was paid with the only source of its colour beside a
// held card that needs it, though two other lands pay the pip as {2}.
// The held cards' climb left the Mountain out, the planner paid {2} with
// the two Plains, and no single step reached Plains and Island.

type tap66Card struct{ name, typeLine, oracle string }

var (
	tap66Plains   = tap66Card{"Plains", "Basic Land — Plains", "bc71ebf6-2056-41f7-be35-b2e5c34afa99"}
	tap66Island   = tap66Card{"Island", "Basic Land — Island", "b2c6aa39-2d2a-459c-a555-fb48ba993373"}
	tap66Mountain = tap66Card{"Mountain", "Basic Land — Mountain", "a3fb7228-e76b-4e96-a40e-20b5fed75685"}
	tap66Forest   = tap66Card{"Forest", "Basic Land — Forest", "b34bb2dc-c1af-4d77-b0b3-a0fb342a5fc6"}
	tap66Swamp    = tap66Card{"Swamp", "Basic Land — Swamp", "56719f6a-1a6c-4c0a-8d21-18f7d7350b68"}
	tap66Conflu   = tap66Card{"Mana Confluence", "Land", "d0ee5bdc-2b69-4b73-9a20-ffcc18783b29"}
)

// tap66Pay seats `board` in seat 0's precombat main, puts the `held`
// instants in hand, auto-taps a sorcery costing `cost`, and returns the
// names of the permanents it tapped (sorted) and the mana left floating.
func tap66Pay(t *testing.T, board []tap66Card, held []string, cost string) ([]string, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMainOf(t, g, 0)
	p := g.Seats[0]
	p.Hand.Cards = nil
	for _, c := range board {
		effectstest.PushCatalogPermanent(g, p.ID, c.name, c.typeLine, c.oracle, false)
	}
	for _, h := range held {
		effectstest.HandSpell(p, "Held", "Instant", h)
	}
	id := effectstest.HandSpell(p, "Paid", "Sorcery", cost)
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped %s: %v", cost, err)
	}
	var tapped []string
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p.ID && c.Tapped {
			tapped = append(tapped, c.Name)
		}
	}
	slices.Sort(tapped)
	return tapped, p.ManaPool.Total()
}

func TestAutoTapPaysATwobridPipAsGenericToKeepAHeldCard(t *testing.T) {
	for _, tc := range []struct {
		name  string
		board []tap66Card
		held  string
		cost  string
		want  []string
	}{
		{"issue's order", []tap66Card{tap66Plains, tap66Plains, tap66Mountain, tap66Island}, "{W}{R}", "{2/R}", []string{"Island", "Plains"}},
		{"Island first", []tap66Card{tap66Island, tap66Plains, tap66Plains, tap66Mountain}, "{W}{R}", "{2/R}", []string{"Island", "Plains"}},
		{"Mountain first", []tap66Card{tap66Mountain, tap66Plains, tap66Plains, tap66Island}, "{W}{R}", "{2/R}", []string{"Island", "Plains"}},
		{"beside Mana Confluence", []tap66Card{tap66Forest, tap66Forest, tap66Plains, tap66Conflu}, "{W}{W}", "{2/W}", []string{"Forest", "Forest"}},
	} {
		tapped, float := tap66Pay(t, tc.board, []string{tc.held}, tc.cost)
		if !slices.Equal(tapped, tc.want) || float != 0 {
			t.Errorf("%s: %s tapped %v and floated %d; want %v, nothing floating, so the held %s stays payable", tc.name, tc.cost, tapped, float, tc.want, tc.held)
		}
	}
}

// The guards: with nothing held the pip still costs one tap, and a held
// card that only two extra taps would save is not saved (ADR 0136, #7038).
func TestAutoTapTwobridHeldIsBounded(t *testing.T) {
	tapped, _ := tap66Pay(t, []tap66Card{tap66Plains, tap66Plains, tap66Mountain, tap66Island}, nil, "{2/R}")
	if !slices.Equal(tapped, []string{"Mountain"}) {
		t.Errorf("{2/R} with nothing held tapped %v; want the Mountain alone", tapped)
	}
	board := []tap66Card{tap66Plains, tap66Plains, tap66Island, tap66Island, tap66Swamp, tap66Swamp}
	tapped, _ = tap66Pay(t, board, []string{"{W}{W}"}, "{2/W}{2/W}")
	if !slices.Equal(tapped, []string{"Plains", "Plains"}) {
		t.Errorf("{2/W}{2/W} beside a held {W}{W} tapped %v; want the two Plains (four lands is two taps more)", tapped)
	}
}

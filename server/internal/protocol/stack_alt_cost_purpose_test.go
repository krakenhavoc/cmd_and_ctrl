package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// stack_alt_cost_purpose_test.go — #6657. A spell on the stack carries
// each alternative cost's key and declared purpose, so a seat reading an
// opponent's overloaded Damn (StackItemView.AltCost "overload") can see
// the wipe it is, which the card's own purpose (one target) does not say.
func TestStackCardCarriesAlternativeCostPurposes(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	const oracle = "test-view-overload-wipe"

	prevAlts := game.CatalogAlternativeCosts
	game.CatalogAlternativeCosts = func(id string) []game.AlternativeCost {
		if id != oracle {
			return nil
		}
		return []game.AlternativeCost{
			{Key: "overload", Label: "Overload {2}{W}{W}", ManaCost: "{2}{W}{W}", ClearsTargets: true,
				Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy}}},
			{Key: "plain", Label: "No purpose", ManaCost: "{1}"},
		}
	}
	t.Cleanup(func() { game.CatalogAlternativeCosts = prevAlts })

	c := game.NewCard("Test Damn", them.ID)
	c.TypeLine = "Sorcery"
	c.OracleID = oracle
	c.KnownBy = map[uuid.UUID]bool{me.ID: true, them.ID: true}
	g.Stack.PushTop(c)

	v := ViewOfGameFor(g, me.ID.String())
	var got *CardView
	for i := range v.Stack.Cards {
		if v.Stack.Cards[i].InstanceID == c.InstanceID.String() {
			got = &v.Stack.Cards[i]
		}
	}
	if got == nil {
		t.Fatalf("stack view missing the seeded card")
	}
	if len(got.AlternativeCosts) != 1 || got.AlternativeCosts[0].Key != "overload" {
		t.Fatalf("stack offers = %+v, want overload only (the one with a purpose)", got.AlternativeCosts)
	}
	if s := got.AlternativeCosts[0].Purpose.Sweep; s == nil || s.Matches != "creatures" || s.How != "destroy" {
		t.Errorf("overload purpose = %+v, want a destroy-creatures sweep", got.AlternativeCosts[0].Purpose)
	}
}

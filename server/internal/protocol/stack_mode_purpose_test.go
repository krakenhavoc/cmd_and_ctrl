package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// stack_mode_purpose_test.go — #8390. A modal spell on the stack carries
// each option's label and declared purpose, so a seat reading an
// opponent's Austere Command (StackItemView.Modes [2, 3]) can see the
// wipe it is. The card declares no card-level purpose, and before #8390
// its stack card carried no modes either, so nothing on the wire said it
// was a sweep.
func TestStackCardCarriesModePurposes(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	const oracle = "test-view-modal-wipe"
	const plain = "test-view-modal-plain"

	prev := game.CatalogModeSpec
	game.CatalogModeSpec = func(id string) *game.ModeSpec {
		switch id {
		case oracle:
			return &game.ModeSpec{Prompt: "Choose two", Min: 2, Max: 2, Options: []game.ModeOption{
				{Label: "Destroy all artifacts.", Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepArtifacts, How: game.SweepDestroy}}},
				{Label: "Destroy all creatures.", Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy}}},
				{Label: "You gain 3 life."},
			}}
		case plain:
			return &game.ModeSpec{Prompt: "Choose one", Min: 1, Max: 1, Options: []game.ModeOption{
				{Label: "Draw a card."}, {Label: "Scry 2."},
			}}
		}
		return nil
	}
	t.Cleanup(func() { game.CatalogModeSpec = prev })

	push := func(name, id string) game.Card {
		c := game.NewCard(name, them.ID)
		c.TypeLine = "Sorcery"
		c.OracleID = id
		c.KnownBy = map[uuid.UUID]bool{me.ID: true, them.ID: true}
		g.Stack.PushTop(c)
		return c
	}
	wipe := push("Test Command", oracle)
	quiet := push("Test Charm", plain)

	v := ViewOfGameFor(g, me.ID.String())
	find := func(c game.Card) *CardView {
		for i := range v.Stack.Cards {
			if v.Stack.Cards[i].InstanceID == c.InstanceID.String() {
				return &v.Stack.Cards[i]
			}
		}
		t.Fatalf("stack view missing %s", c.Name)
		return nil
	}
	got := find(wipe)
	if got.Modes == nil || len(got.Modes.Options) != 3 {
		t.Fatalf("stack modes = %+v, want the three options", got.Modes)
	}
	if got.Modes.Min != 2 || got.Modes.Max != 2 || got.Modes.Prompt != "Choose two" {
		t.Errorf("stack mode bounds = %d..%d %q, want the printed 2..2 \"Choose two\"", got.Modes.Min, got.Modes.Max, got.Modes.Prompt)
	}
	if s := got.Modes.Options[1].Purpose; s == nil || s.Sweep == nil || s.Sweep.Matches != "creatures" || s.Sweep.How != "destroy" {
		t.Errorf("option 1 purpose = %+v, want a destroy-creatures sweep", got.Modes.Options[1].Purpose)
	}
	if got.Modes.Options[2].Purpose != nil || got.Modes.Options[2].Label != "You gain 3 life." {
		t.Errorf("option 2 = %+v, want its label and no purpose", got.Modes.Options[2])
	}
	for _, o := range got.Modes.Options {
		if o.LegalTargets != nil || o.Clauses != nil {
			t.Errorf("option %q carries a per-seat legal set on the stack", o.Label)
		}
	}
	if q := find(quiet); q.Modes != nil {
		t.Errorf("a modal spell whose options declare nothing carries modes = %+v, want none", q.Modes)
	}
}

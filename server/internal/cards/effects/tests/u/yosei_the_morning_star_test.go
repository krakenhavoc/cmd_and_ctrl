package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const yoseiOracle = "5c2d0ead-8bfc-4ca7-9b38-2fc07af1c1d5"

func TestYoseiIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(yoseiOracle)
	if !ok || spec.Name != "Yosei, the Morning Star" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Yosei: ok %v, spec %+v", ok, spec)
	}
	if len(spec.PrintedKeywords) != 1 || spec.PrintedKeywords[0] != "flying" {
		t.Errorf("printed keywords %v, want [flying]", spec.PrintedKeywords)
	}
}

// yoseiDies puts Yosei on seat 0's battlefield beside three permanents of
// seat 1 and one of seat 2, destroys it, and names seat 1 for the player
// clause. It returns the permanents prompt and the ids.
func yoseiDies(t *testing.T) (g *game.Game, prompt *game.PendingChoice, theirs []uuid.UUID, other uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.AdvanceToMain(t, g)
	yosei := effectstest.B12Push(g, me.ID, "Yosei, the Morning Star", "Legendary Creature — Dragon Spirit", yoseiOracle, 5, 5)
	for _, n := range []string{"A", "B", "C"} {
		theirs = append(theirs, effectstest.B12Creature(g, opp.ID, "Their "+n, "Creature — Bear", 2, 2))
	}
	other = effectstest.B12Creature(g, third.ID, "Third's Bear", "Creature — Bear", 2, 2)
	effectstest.Destroy(t, g, yosei)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil || p.Reason != "target player" {
		t.Fatalf("no target player prompt as Yosei died; pending %d", len(g.PendingChoices))
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
		t.Fatalf("ResolvePickTarget player: %v", err)
	}
	prompt = effectstest.LatestPickTarget(g, me.ID)
	if prompt == nil {
		t.Fatal("no prompt for the permanents")
	}
	return g, prompt, theirs, other
}

func TestYoseiTapsOnlyThatPlayersPermanentsAndSkipsTheirUntap(t *testing.T) {
	g, p, theirs, other := yoseiDies(t)
	me := g.Seats[0]
	if effectstest.HasID(p.PickTargetCards, other) {
		t.Fatal("a permanent another player controls was offered")
	}
	for _, id := range theirs {
		if !effectstest.HasID(p.PickTargetCards, id) {
			t.Fatalf("their permanent %s was not offered", id)
		}
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: theirs[0]}, {Kind: game.TargetCard, ID: theirs[1]}}); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i, id := range theirs {
		c, _ := effectstest.BattlefieldCard(g, id)
		if want := i < 2; c.Tapped != want {
			t.Errorf("their permanent %d tapped %v, want %v", i, c.Tapped, want)
		}
	}
	// Their next untap step is skipped: the two stay tapped through it.
	effectstest.B39NextTurnOf(t, g, 1)
	effectstest.AdvanceToMain(t, g)
	if g.Turn.ActiveSeat != 1 {
		t.Fatalf("active seat %d, want the targeted player's turn", g.Turn.ActiveSeat)
	}
	for _, id := range theirs[:2] {
		if c, _ := effectstest.BattlefieldCard(g, id); !c.Tapped {
			t.Error("a tapped permanent untapped in the skipped untap step")
		}
	}
}

func TestYoseiCanTapNothing(t *testing.T) {
	g, p, theirs, _ := yoseiDies(t)
	if err := g.ResolvePickTargets(p.ID, g.Seats[0].ID, nil); err != nil {
		t.Fatalf("choosing no permanents: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range theirs {
		if c, _ := effectstest.BattlefieldCard(g, id); c.Tapped {
			t.Error("a permanent was tapped with none chosen")
		}
	}
}

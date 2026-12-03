package testsp

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

var phMetaCrisis = effectstest.PlaneFixture{Oracle: "96e26369-ae5d-4a77-adaa-d34b25af076f", Name: "Human—Time Lord Meta-Crisis", TypeLine: "Phenomenon"}

func TestF264MetaCrisisIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, phMetaCrisis)
}

// Human—Time Lord Meta-Crisis: each player with a creature chooses a
// first one and may choose a second (asked only when they control
// another); a player with none is not asked. Each chooser gets a
// non-legendary token copy of their first, and a player who chose a
// second puts +1/+1 counters equal to its power on that token.
func TestF264MetaCrisisCopiesTheFirstAndCountsTheSecond(t *testing.T) {
	g, _ := encounterPhenomenon(t, phMetaCrisis)
	order := effects.ApnapPlayers(g)
	if len(order) < 3 {
		t.Fatalf("%d players, want at least 3", len(order))
	}
	a, b, c := order[0], order[1], order[2]
	doctor := effectstest.B12Creature(g, a, "Meta Doctor", "Legendary Creature — Human Time Lord", 3, 3)
	companion := effectstest.B12Creature(g, a, "Meta Companion", "Creature — Human", 4, 4)
	bear := effectstest.B12Creature(g, b, "Meta Bear", "Creature — Bear", 2, 2)
	elk := effectstest.B12Creature(g, c, "Meta Elk", "Creature — Elk", 3, 3)
	effectstest.B12Creature(g, c, "Meta Wolf", "Creature — Wolf", 5, 5)
	// Any later seat controls nothing and is never asked.

	effectstest.PassPriorityAroundTable(t, g)
	type ask struct {
		chooser uuid.UUID
		offered int
		min     int
	}
	var asks []ask
	answers := map[uuid.UUID][][]uuid.UUID{
		a: {{doctor}, {companion}},
		b: {{bear}},
		c: {{elk}, nil}, // declines a second creature
	}
	for range 10 {
		if len(g.PendingChoices) == 0 {
			break
		}
		pc := g.PendingChoices[0]
		asks = append(asks, ask{pc.Chooser, len(pc.ChooseCards), pc.ChooseMin})
		if !g.CaptureSnapshot().Restorable() {
			t.Fatal("a table waiting on a Meta-Crisis choice is not a restore point")
		}
		next := answers[pc.Chooser]
		if len(next) == 0 {
			t.Fatalf("%v asked more than expected", pc.Chooser)
		}
		answers[pc.Chooser] = next[1:]
		if err := g.ResolveChooseCards(pc.ID, pc.Chooser, next[0]); err != nil {
			t.Fatal(err)
		}
	}
	want := []ask{{a, 2, 1}, {a, 1, 0}, {b, 1, 1}, {c, 2, 1}, {c, 1, 0}}
	if len(asks) != len(want) {
		t.Fatalf("asked %+v, want %+v", asks, want)
	}
	for i := range want {
		if asks[i] != want[i] {
			t.Fatalf("ask %d is %+v, want %+v", i, asks[i], want[i])
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, phMetaCrisis)

	// A's copy of the legendary Doctor is not legendary, so both stay, and
	// carries four counters (the Companion's power).
	tok := phTokenOf(t, g, a, "Meta Doctor")
	v := effectstest.LayeredCard(t, g, tok)
	if strings.Contains(v.TypeLine, "Legendary") {
		t.Errorf("A's copy is %q, want it not legendary", v.TypeLine)
	}
	if !effects.OnBattlefield(g, doctor) {
		t.Error("the original Doctor died to the legend rule")
	}
	if n := v.Counters[game.CounterPlusOne]; n != 4 {
		t.Errorf("A's copy has %d +1/+1 counters, want 4", n)
	}
	if n := effectstest.LayeredCard(t, g, phTokenOf(t, g, b, "Meta Bear")).Counters[game.CounterPlusOne]; n != 0 {
		t.Errorf("B's copy has %d counters with no second creature", n)
	}
	if n := effectstest.LayeredCard(t, g, phTokenOf(t, g, c, "Meta Elk")).Counters[game.CounterPlusOne]; n != 0 {
		t.Errorf("C's copy has %d counters after declining a second creature", n)
	}
	for _, p := range order[3:] {
		for _, card := range g.Battlefield.Cards {
			if card.Controller == p && card.IsToken() {
				t.Errorf("%v, with no creature, got a token", p)
			}
		}
	}
}

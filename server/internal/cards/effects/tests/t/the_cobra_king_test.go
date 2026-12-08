package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_cobra_king_test.go — S9-14: the upkeep token, then the reflexive
// modal trigger with a target clause per mode, gated on five or more
// Snakes and/or Serpents.

const theCobraKingOracle = "b7773555-7e0f-44bd-8140-686ca71263c9"

// cobraKingTable puts The Cobra King and `snakes` more Snakes on seat 0's
// battlefield and an opposing Bear on seat 1's.
func cobraKingTable(t *testing.T, snakes int) (*game.Game, *game.Player, []uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	king := effectstest.B12Push(g, me.ID, "The Cobra King", "Legendary Creature — Snake Hawk Warrior", theCobraKingOracle, 5, 2)
	ids := []uuid.UUID{king}
	for i := 0; i < snakes; i++ {
		ids = append(ids, effectstest.B12Creature(g, me.ID, "Snake", "Creature — Snake", 1, 1))
	}
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	return g, me, ids, bear
}

func cobraCoils(g *game.Game, owner uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Cobra Coil" && c.Controller == owner {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

func TestTheCobraKingStrikeHardAtFive(t *testing.T) {
	g, me, ids, _ := cobraKingTable(t, 3)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	coils := cobraCoils(g, me.ID)
	if len(coils) != 1 {
		t.Fatalf("%d Cobra Coils, want 1", len(coils))
	}
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no mode prompt with five Snakes and Serpents")
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{1}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	want := map[uuid.UUID]bool{}
	for _, id := range append(ids, coils...) {
		want[id] = true
	}
	for _, c := range g.Battlefield.Cards {
		got := c.Counters[game.CounterPlusOne]
		if want[c.InstanceID] && got != 1 {
			t.Errorf("%s has %d +1/+1 counters, want 1", c.Name, got)
		}
		if !want[c.InstanceID] && got != 0 {
			t.Errorf("%s (not a Snake or Serpent of yours) has a +1/+1 counter", c.Name)
		}
	}
}

func TestTheCobraKingStrikeFirstFights(t *testing.T) {
	g, me, ids, bear := cobraKingTable(t, 3)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no mode prompt with five Snakes and Serpents")
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{0}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	effectstest.PickCard(t, g, me.ID, ids[0]) // the King, 5 power
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Fatal("the Bear survived a fight with the 5-power King")
	}
	if g.Battlefield.Contains(ids[0]) {
		t.Fatal("the King (toughness 2) took no damage back from the 2-power Bear")
	}
}

func TestTheCobraKingNoChoiceBelowFive(t *testing.T) {
	g, me, _, _ := cobraKingTable(t, 2)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if len(cobraCoils(g, me.ID)) != 1 {
		t.Fatal("no Cobra Coil")
	}
	if effectstest.ModePickChoiceFor(g, me.ID) != nil {
		t.Fatal("a mode prompt with only four Snakes and Serpents")
	}
}

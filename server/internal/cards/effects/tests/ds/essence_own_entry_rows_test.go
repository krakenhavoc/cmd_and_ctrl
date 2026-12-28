package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 614.12, 616.1c, 616.1f, 707.5: once Essence of the Wild's copy effect has
// been applied, the entering creature would exist on the battlefield as an
// Essence, so its own printed "enters with" / "enters tapped" abilities no
// longer apply.

const (
	copyA1Essence  = "9d105f83-583d-438b-8f26-b39e818ed295"
	copyA1Bloatfly = "fc50e254-71bc-46b3-93e6-c6eb820a3473"
	copyA1Legion   = "6e5fd8b4-d81a-4ed6-b389-21445351bb43"
)

func copyA1SeedEssence(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.B12Push(g, owner, "Essence of the Wild", "Creature — Avatar", copyA1Essence, 6, 6)
}

// Control: without an Essence the two cards do what they print.
func TestCopyA1OwnEntryRowsApplyWithoutEssence(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	fly := effectstest.CastCatalogSpell(t, g, "Bloatfly Swarm", "Creature — Insect Mutant", copyA1Bloatfly, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.DcCard(t, g, fly); c.Name != "Bloatfly Swarm" || c.Counters[game.CounterPlusOne] != 5 {
		t.Fatalf("%q entered with %d +1/+1 counters, want Bloatfly Swarm with 5", c.Name, c.Counters[game.CounterPlusOne])
	}
}

// Control: a vanilla creature enters as an Essence, untapped, no counters.
func TestCopyA1VanillaCreatureEntersAsEssence(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	copyA1SeedEssence(g, me.ID)
	id := effectstest.CastCatalogSpell(t, g, "Plain Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.DcCard(t, g, id); c.Name != "Essence of the Wild" || c.Tapped || len(c.Counters) != 0 {
		t.Fatalf("entered as %q tapped=%v counters=%v, want a plain Essence", c.Name, c.Tapped, c.Counters)
	}
}

func TestCopyA1EntersWithCountersIsLostWhenItEntersAsAnEssence(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	copyA1SeedEssence(g, me.ID)
	id := effectstest.CastCatalogSpell(t, g, "Bloatfly Swarm", "Creature — Insect Mutant", copyA1Bloatfly, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.DcCard(t, g, id)
	if c.Name != "Essence of the Wild" {
		t.Fatalf("entered as %q, want an Essence of the Wild", c.Name)
	}
	if n := c.Counters[game.CounterPlusOne]; n != 0 {
		t.Errorf("the Essence entered with %d +1/+1 counters from Bloatfly Swarm's own text, want 0", n)
	}
}

func TestCopyA1EntersTappedIsLostWhenItEntersAsAnEssence(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	copyA1SeedEssence(g, me.ID)
	id := effectstest.CastCatalogSpell(t, g, "Rotting Legion", "Creature — Zombie", copyA1Legion, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.DcCard(t, g, id)
	if c.Name != "Essence of the Wild" {
		t.Fatalf("entered as %q, want an Essence of the Wild", c.Name)
	}
	if c.Tapped {
		t.Error("the Essence entered tapped because of Rotting Legion's own text, want untapped")
	}
}

// A Clone of a Bloatfly Swarm still has the copied card's own entry rows (CR
// 707.5), and the next creature under Essence has none of its own.
func TestCopyA1ACloneKeepsTheCopiedCardsEntryRows(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	fly := effectstest.CastCatalogSpell(t, g, "Bloatfly Swarm", "Creature — Insect Mutant", copyA1Bloatfly, nil)
	effectstest.PassPriorityAroundTable(t, g)
	// Control: without Essence the Clone has the Swarm's own entry counters.
	ctl := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, fly)
	if c := effectstest.DcCard(t, g, ctl); c.Name != "Bloatfly Swarm" || c.Counters[game.CounterPlusOne] != 5 {
		t.Fatalf("the Clone is %q with %d counters, want Bloatfly Swarm with 5", c.Name, c.Counters[game.CounterPlusOne])
	}
	copyA1SeedEssence(g, me.ID)
	token := effectstest.CastCatalogSpell(t, g, "Rotting Legion", "Creature — Zombie", copyA1Legion, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.DcCard(t, g, token); c.Name != "Essence of the Wild" || c.Tapped {
		t.Errorf("entered as %q tapped=%v, want an untapped Essence", c.Name, c.Tapped)
	}
}

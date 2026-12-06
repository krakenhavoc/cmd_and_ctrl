package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f202_test.go — GAP7 batch f202 (#6479).

const (
	f202Snowfall     = "15e7c155-a6d2-494b-970d-583f0e270eed"
	f202SevenDwarves = "526ca4a9-3f50-4f7a-8169-2bda95792401"
)

func TestF202SnowfallIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, f202Snowfall, "Princess Snowfall")
}

func f202WithSevenDwarves(t *testing.T) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = f205Pool{cards: []game.Card{
		{Name: "Seven Dwarves", OracleID: f202SevenDwarves, TypeLine: "Creature — Dwarf", ManaCost: "{1}{R}", Power: 2, Toughness: 2},
	}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func f202Dwarves(g *game.Game, controller uuid.UUID) (permanents, tokens int) {
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.Name == "Seven Dwarves" {
			permanents++
			if c.IsToken() {
				tokens++
			}
		}
	}
	return permanents, tokens
}

func TestF202SnowfallCopiesSevenDwarvesAndEachDwarfPings(t *testing.T) {
	f202WithSevenDwarves(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	// A Dwarf already in play: the new token makes two, so the strike is 2.
	effectstest.B12Push(g, me.ID, "Seven Dwarves", "Creature — Dwarf", f202SevenDwarves, 2, 2)
	before := opp.Life
	effectstest.CastCatalogSpell(t, g, "Princess Snowfall", "Legendary Snow Creature — Human Noble", f202Snowfall, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.PassUntilPickTarget(t, g, me.ID); p != nil {
		effectstest.PickPlayer(t, g, me.ID, opp.ID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	perms, tokens := f202Dwarves(g, me.ID)
	if tokens != 1 || perms != 2 {
		t.Fatalf("Seven Dwarves permanents %d (tokens %d), want 2 (1)", perms, tokens)
	}
	if opp.Life != before-2 {
		t.Errorf("the opponent is at %d, want %d: two Dwarves deal 1 each", opp.Life, before-2)
	}
}

func TestF202SnowfallMakesNothingWithoutAPool(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Princess Snowfall", "Legendary Snow Creature — Human Noble", f202Snowfall, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if _, tokens := f202Dwarves(g, me.ID); tokens != 0 {
		t.Errorf("%d tokens with no catalog pool, want none", tokens)
	}
}

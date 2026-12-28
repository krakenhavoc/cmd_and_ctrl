package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap78_float_colour_test.go — tap78, #8987. A plan can tap the
// right sources and still float the wrong colour: the pool paid the
// generic part colourless first, then W U B R G, and a filter land's free
// pick took a colour the cost did not book, neither asking which colour a
// held card needs. Boards from tap76's two-spell probe, on real rows.

var (
	tap78Sanctuary = tap74Source{"Selesnya Sanctuary", "Land", "00ef1c55-dea1-4564-bd57-66de86cba4df"}
	tap78Garrison  = tap74Source{"Boros Garrison", "Land", "8fa3ac81-3dfe-4565-be99-5554f7597b4b"}
	tap78Aqueduct  = tap74Source{"Dimir Aqueduct", "Land", "378a1d57-e2f1-4b84-9692-1564602e9e99"}
	tap78Chancery  = tap74Source{"Azorius Chancery", "Land", "189fc8f4-17ac-4f1d-82c8-8401445bdaf4"}
	tap78Heath     = tap74Source{"Fetid Heath", "Land", "42bf259d-4bb9-49c3-b4ec-223dca62f4d6"}
	tap78Plains    = tap74Source{"Plains", "Basic Land — Plains", ""}
)

// Sanctuary and Aqueduct pay {2}{U}. The pool used to pay the {2} with
// {W}{B} and float the {G}; paid with {G}{W}, the {B} floats and Boros
// Garrison pays the held {1}{B}'s {1}.
func TestAutoTapPoolKeepsAHeldCardsColourWhenPayingGeneric(t *testing.T) {
	g, me, _ := tap74Board(t, tap78Sanctuary, tap78Garrison, tap78Aqueduct)
	a := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{2}{U}", "")
	b := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{1}{B}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{2}{U}: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held {1}{B} is not offered after the {2}{U} (pool %v)", me.ManaPool)
	}
	if err := g.CastSpell(me.ID, b, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{B}: %v", err)
	}
}

// Plains funds Fetid Heath for {B}: the Heath used to make {W}{B} and
// float the {W}. Making {B}{B}, the {B} floats and Azorius Chancery pays
// the held {1}{B}'s {1}.
func TestAutoTapFilterLandsFreePickKeepsAHeldCardsColour(t *testing.T) {
	g, me, _ := tap74Board(t, tap78Chancery, tap78Plains, tap78Heath)
	a := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{B}", "")
	b := effectstest.HandCardOf(g, me, "Test Doom Two", "Sorcery", "{1}{B}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{B}: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held {1}{B} is not offered after the {B} (pool %v)", me.ManaPool)
	}
}

// Guard: with nothing held, the pool's generic spend keeps its order
// (colourless, then W U B R G): {2}{U} from Sanctuary and Aqueduct pays
// the {2} with {W}{B} and floats the {G}.
func TestAutoTapPoolSpendOrderIsUnchangedWithNothingHeld(t *testing.T) {
	g, me, _ := tap74Board(t, tap78Sanctuary, tap78Aqueduct)
	a := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{2}{U}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{2}{U}: %v", err)
	}
	if me.ManaPool.Total() != 1 || me.ManaPool.CountColor("G") != 1 {
		t.Errorf("pool %v, want {G}: with nothing held the generic is paid W U B R G", me.ManaPool)
	}
}

// Simic Growth Chamber and a Forest pay a {1}{G} with a held {U}: the
// Forest's {G} pays the pip, and the pool pays the {1} with the Chamber's
// {G}, not its {U} (U comes before G in the old order). The held-cards
// judge reads the same order (floatAfter), so it takes the plan.
func TestAutoTapPoolKeepsABounceLandsHeldColour(t *testing.T) {
	g, me, _ := tap74Board(t, tap74Chamber, tap74Forest)
	a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{1}{G}", "")
	b := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{U}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{G}: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held {U} is not offered after the {1}{G} (pool %v)", me.ManaPool)
	}
}

// The same board for an X spell: {X}{G} at X=1 pays X from the Chamber's
// {G} and floats its {U}.
func TestAutoTapPoolKeepsAHeldColourOnX(t *testing.T) {
	g, me, _ := tap74Board(t, tap74Chamber, tap74Forest)
	a := effectstest.HandCardOf(g, me, "Test Burst", "Sorcery", "{X}{G}", "")
	b := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{U}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true, XValue: 1}); err != nil {
		t.Fatalf("{X}{G}: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held {U} is not offered after the {X}{G} (pool %v)", me.ManaPool)
	}
}

// Guard: a manual payment is untouched. With {W}{U}{B} floating and a
// {W} held, a {1}{U} cast without AutoTap pays the {1} W U B R G and
// leaves the {B}; the same cast with AutoTap leaves the {W}.
func TestPoolSpendForAManualCastIgnoresHeldCards(t *testing.T) {
	for _, auto := range []bool{false, true} {
		g, me, _ := tap74Board(t)
		effectstest.HandCardOf(g, me, "Test Ward", "Sorcery", "{W}", "")
		c := effectstest.HandCardOf(g, me, "Test Ponder", "Sorcery", "{1}{U}", "")
		g.WithWriteLock(func() {
			me.ManaPool = game.ManaPool{{Color: "W"}, {Color: "U"}, {Color: "B"}}
		})
		if err := g.CastSpell(me.ID, c, game.CastSpellParams{Strict: true, AutoTap: auto}); err != nil {
			t.Fatalf("{1}{U} (auto %v): %v", auto, err)
		}
		want := "B"
		if auto {
			want = "W"
		}
		if me.ManaPool.CountColor(want) != 1 || me.ManaPool.Total() != 1 {
			t.Errorf("auto %v: pool %v, want {%s}", auto, me.ManaPool, want)
		}
	}
}

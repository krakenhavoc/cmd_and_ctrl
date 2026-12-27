package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap80_funding_colour_test.go — tap80, #9051 and #9052. Two
// places still spent the colour a held card needs when other mana from the
// same taps could pay: the mana a two-mana source puts toward a Signet's or
// a filter land's {1} (#9051), and a twobrid pip paid with its colour
// (#9052). Boards from tap78's two-spell probe, on real rows.

var (
	tap80Turf        = tap74Source{"Gruul Turf", "Land", "657243dd-e479-4f4b-99d2-09b55d833a35"}
	tap80DimirSignet = tap74Source{"Dimir Signet", "Artifact", "7d881c57-0bd9-4c57-aa4a-b10808b86143"}
	tap80Boilerworks = tap74Source{"Izzet Boilerworks", "Land", "1cb9d94a-3039-4f2e-8fcc-6996f9a45f74"}
	tap80Mossfire    = tap74Source{"Mossfire Valley", "Land", "23bbd091-f6ff-4514-97aa-42c08164b4eb"}
	tap80Basilica    = tap74Source{"Orzhov Basilica", "Land", "aa00ae0b-7c0f-427e-8102-ce0e2a6af5df"}
)

// #9051, probe seed 1 trial 465: Gruul Turf funds Dimir Signet for a {U}.
// Funded with the Turf's {R}, the {B}{G} float and the held {R} is
// stranded; funded with its {G}, the {B}{R} float.
func TestAutoTapFundsASignetWithTheColourNoHeldCardNeeds(t *testing.T) {
	g, me, _ := tap74Board(t, tap80Turf, tap80DimirSignet)
	a := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{U}", "")
	b := effectstest.HandCardOf(g, me, "Test Shock", "Sorcery", "{R}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{U}: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held {R} is not offered after the {U} (pool %v)", me.ManaPool)
	}
}

// #9051, probe seed 1 trial 615: Izzet Boilerworks funds Mossfire Valley
// for {1}{G}. Funded with the Boilerworks' {U}, the {R} floats beside a
// held {U}; funded with its {R}, the {U} floats.
func TestAutoTapFundsAFilterLandWithTheColourNoHeldCardNeeds(t *testing.T) {
	g, me, _ := tap74Board(t, tap80Boilerworks, tap80Mossfire)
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

// Guard (#9051): with nothing held, Gruul Turf funds Dimir Signet as it
// did, and the cast pays.
func TestAutoTapFundsASignetAsBeforeWithNothingHeld(t *testing.T) {
	g, me, ids := tap74Board(t, tap80Turf, tap80DimirSignet)
	a := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{U}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{U}: %v", err)
	}
	if !tap74Tapped(g, ids["Gruul Turf"]) || !tap74Tapped(g, ids["Dimir Signet"]) {
		t.Errorf("want the Turf and the Signet tapped for {U}")
	}
	if me.ManaPool.Total() != 2 {
		t.Errorf("pool %v, want two mana floating", me.ManaPool)
	}
}

// #9052: Orzhov Basilica and a Plains pay a {2/B}. Paid with the
// Basilica's {B}, the {W} floats beside a held {B}; paid {2} with {W}{W},
// the {B} floats.
func TestAutoTapPaysATwobridPipAsTwoForAHeldCardsColour(t *testing.T) {
	g, me, _ := tap74Board(t, tap80Basilica, tap78Plains)
	a := effectstest.HandCardOf(g, me, "Test Mourning", "Sorcery", "{2/B}", "")
	b := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{B}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{2/B}: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held {B} is not offered after the {2/B} (pool %v)", me.ManaPool)
	}
}

// Guard (#9052): with nothing held, the {2/B} is paid with the Basilica's
// {B} alone and the Plains stays untapped.
func TestAutoTapPaysATwobridPipWithItsColourWithNothingHeld(t *testing.T) {
	g, me, ids := tap74Board(t, tap80Basilica, tap78Plains)
	a := effectstest.HandCardOf(g, me, "Test Mourning", "Sorcery", "{2/B}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{2/B}: %v", err)
	}
	if tap74Tapped(g, ids["Plains"]) {
		t.Error("the Plains was tapped: with nothing held the Basilica's {B} pays the {2/B}")
	}
	if me.ManaPool.Total() != 1 || me.ManaPool.CountColor("W") != 1 {
		t.Errorf("pool %v, want {W}", me.ManaPool)
	}
}

// #9052, probe seed 2 trial 2155: a {2/R} with no {R} on the board is two
// generic. Azorius Chancery alone paid it with {W}{U} beside a held {U}:
// the held-cards judge read no float for a twobrid pip its colour can't
// pay (floatAfter), so it never weighed tapping the Forest too, where
// {G}{W} pay the {2} and the {U} floats.
func TestAutoTapWeighsATwobridPipPaidAsTwoForAHeldCard(t *testing.T) {
	g, me, _ := tap74Board(t, tap74Forest, tap78Chancery)
	a := effectstest.HandCardOf(g, me, "Test Flare", "Sorcery", "{2/R}", "")
	b := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{U}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{2/R}: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held {U} is not offered after the {2/R} (pool %v)", me.ManaPool)
	}
}

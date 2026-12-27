package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap83_chain_swap_test.go — tap83, #9188 and #9189. Two shapes
// from tap80's two-spell probe where the auto-tapper strands a held card
// that the same or one more tap would keep: a filter land's chain taken
// where a basic pays with the same taps (#9188), and a two-mana source
// that funds one Signet where funding two keeps the held card (#9189).

// #9188: Plains, Mossfire Valley and Dimir Aqueduct pay {1}{U} beside a
// held {B}. Through the Aqueduct's {B} into Mossfire the {G} floats; the
// Aqueduct and the Plains pay it with the same two taps and float {B}.
func TestAutoTapPaysWithABasicOverAFilterChainForAHeldColour(t *testing.T) {
	g, me, _ := tap74Board(t, tap78Plains, tap80Mossfire, tap78Aqueduct)
	a := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{1}{U}", "")
	b := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{B}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{U}: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held {B} is not offered after the {1}{U} (pool %v)", me.ManaPool)
	}
}

// Guard (#9188): with nothing held, Dimir Aqueduct alone pays {1}{U}, as
// before: the Plains and Mossfire Valley stay untapped.
func TestAutoTapPaysTheFilterBoardWithTheAqueductWithNothingHeld(t *testing.T) {
	g, me, ids := tap74Board(t, tap78Plains, tap80Mossfire, tap78Aqueduct)
	a := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{1}{U}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{U}: %v", err)
	}
	if !tap74Tapped(g, ids["Dimir Aqueduct"]) || tap74Tapped(g, ids["Plains"]) || tap74Tapped(g, ids["Mossfire Valley"]) {
		t.Errorf("want Dimir Aqueduct alone tapped for {1}{U}")
	}
}

// #9189: Sol Ring, Simic Signet and Orzhov Signet pay {1}{G} beside a held
// {1}{U}. Sol Ring into one Signet floats {U} alone; its two {C} fund both
// Signets, {G}{U}{W}{B}, which pays {1}{G} and floats {U} and one more.
func TestAutoTapFundsBothSignetsFromSolRingForAHeldCard(t *testing.T) {
	g, me, _ := tap74Board(t, tap74SolRing, tap76Simic, tap76Orzhov)
	a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{1}{G}", "")
	b := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{1}{U}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{G}: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held {1}{U} is not offered after the {1}{G} (pool %v)", me.ManaPool)
	}
}

// #9189: Izzet Boilerworks, Dimir Signet and Boros Signet pay {1}{B}
// beside a held {1}{U}. The Boilerworks' {U} funds Dimir and its {R} funds
// Boros: {U}{B}{R}{W} pays {1}{B} and two float for the held card.
func TestAutoTapFundsBothSignetsFromABounceLandForAHeldCard(t *testing.T) {
	g, me, _ := tap74Board(t, tap80Boilerworks, tap80DimirSignet, tap76Boros)
	a := effectstest.HandCardOf(g, me, "Test Doom", "Sorcery", "{1}{B}", "")
	b := effectstest.HandCardOf(g, me, "Test Study", "Sorcery", "{1}{U}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{B}: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held {1}{U} is not offered after the {1}{B} (pool %v)", me.ManaPool)
	}
}

// Guard (#9189): with nothing held, Sol Ring funds one Signet for {1}{G}
// and the other Signet stays untapped.
func TestAutoTapFundsOneSignetFromSolRingWithNothingHeld(t *testing.T) {
	g, me, ids := tap74Board(t, tap74SolRing, tap76Simic, tap76Orzhov)
	a := effectstest.HandCardOf(g, me, "Test Growth", "Sorcery", "{1}{G}", "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("{1}{G}: %v", err)
	}
	if !tap74Tapped(g, ids["Sol Ring"]) || !tap74Tapped(g, ids["Simic Signet"]) {
		t.Errorf("want Sol Ring and Simic Signet tapped for {1}{G}")
	}
	if tap74Tapped(g, ids["Orzhov Signet"]) {
		t.Error("Orzhov Signet was tapped with nothing held")
	}
}

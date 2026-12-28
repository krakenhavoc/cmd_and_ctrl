package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap86_chain_test.go — tap86, #9305. tap83's two-spell probe left
// held cards stranded inside costed chains: which source funds a Signet
// (shape 1), and one more tap through a filter land or Sol Ring (shape 2).

var tap86Island = tap74Source{"Island", "Basic Land — Island", ""}

func tap86Strands(t *testing.T, aCost, bCost string, sources ...tap74Source) {
	t.Helper()
	g, me, _ := tap74Board(t, sources...)
	a := effectstest.HandCardOf(g, me, "Test A", "Sorcery", aCost, "")
	b := effectstest.HandCardOf(g, me, "Test B", "Sorcery", bCost, "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("%s: %v", aCost, err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if !tap74Offered(g, me, b) {
		t.Fatalf("the held %s is not offered after the %s (pool %v)", bCost, aCost, me.ManaPool)
	}
}

// Shape 1: Island, Selesnya Sanctuary and Dimir Signet pay {1}{U} beside a
// held {B}: the Sanctuary's {G} funds the Signet, {W}{U} pay, {B} floats.
func TestTap86SanctuaryFundsTheSignetForAHeldB(t *testing.T) {
	tap86Strands(t, "{1}{U}", "{B}", tap86Island, tap78Sanctuary, tap80DimirSignet)
}

// Shape 2: Fetid Heath, Mossfire Valley and a Mountain pay {1}{R} beside a
// held {G}: the Mountain pays the {R}, the Heath funds Mossfire, a {G} floats.
func TestTap86MountainBesideHeathAndMossfireForAHeldG(t *testing.T) {
	tap86Strands(t, "{1}{R}", "{G}", tap78Heath, tap80Mossfire, tap74Mountain)
}

// Shape 2: Mossfire Valley, Boros Garrison and a Plains pay {2}{W} beside a
// held {R}: the Plains joins, and a red floats.
func TestTap86PlainsBesideGarrisonAndMossfireForAHeldR(t *testing.T) {
	tap86Strands(t, "{2}{W}", "{R}", tap80Mossfire, tap78Garrison, tap78Plains)
}

// Shape 2: Gruul Turf, Simic Signet and Sol Ring pay {2}{G} beside a held
// {1}{U}: the Turf joins, and {U} plus one more float.
func TestTap86TurfBesideSolRingAndSignetForAHeldU(t *testing.T) {
	tap86Strands(t, "{2}{G}", "{1}{U}", tap80Turf, tap76Simic, tap74SolRing)
}

// tap86Taps is how many of `ids` a cast of `cost` with nothing held taps.
func tap86Taps(t *testing.T, cost string, sources ...tap74Source) int {
	t.Helper()
	g, me, ids := tap74Board(t, sources...)
	a := effectstest.HandCardOf(g, me, "Test A", "Sorcery", cost, "")
	if err := g.CastSpell(me.ID, a, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("%s: %v", cost, err)
	}
	n := 0
	for _, id := range ids {
		if tap74Tapped(g, id) {
			n++
		}
	}
	return n
}

// Guards: with nothing held, no source is tapped beyond the two each cost
// needs, as before.
func TestTap86ChainBoardsTapTwoWithNothingHeld(t *testing.T) {
	for _, tc := range []struct {
		cost    string
		sources []tap74Source
	}{
		{"{1}{R}", []tap74Source{tap78Heath, tap80Mossfire, tap74Mountain}},
		{"{2}{W}", []tap74Source{tap80Mossfire, tap78Garrison, tap78Plains}},
		{"{1}{U}", []tap74Source{tap86Island, tap78Sanctuary, tap80DimirSignet}},
	} {
		if got := tap86Taps(t, tc.cost, tc.sources...); got != 2 {
			t.Errorf("%s with nothing held taps %d sources, want 2", tc.cost, got)
		}
	}
}

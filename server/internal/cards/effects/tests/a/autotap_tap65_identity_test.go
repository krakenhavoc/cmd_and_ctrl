package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap65_identity_test.go — tap65 (#8559). In Commander nothing in
// the deck has a pip of a colour outside the commander's colour identity
// (CR 903.4, CR 903.5c), so a permanent the payer controls but didn't
// bring makes that colour only for a generic cost: a stolen Plains in a
// Temur deck (#6204), a donated Llanowar Elves. The generic order counts
// such a colour for nothing, as it counts {C}, so the off-identity source
// pays a generic before the Island beside it. Ordering only (#1212).

const (
	tap65ElvesOracle = "68954295-54e3-4303-a6bc-fc4547a4e3a3"
	tap65TombOracle  = "23467047-6dba-4498-b783-1ebc4f74b8c2"
)

// tap65Board seats a commander of colour identity `identity` (nil seats
// none) and puts `names` on seat 0's battlefield in order.
func tap65Board(t *testing.T, identity []string, names ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	if identity != nil {
		effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", identity)
	}
	var ids []uuid.UUID
	for _, name := range names {
		switch name {
		case "Birds of Paradise":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Creature — Bird", effectstest.UpfrontBirdsOracle, false))
		case "Llanowar Elves":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Creature — Elf Druid", tap65ElvesOracle, false))
		case "Ancient Tomb":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Land", tap65TombOracle, false))
		default:
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+name, "", false))
		}
	}
	return g, me, ids
}

func tap65Cast(t *testing.T, g *game.Game, me *game.Player, cost string) {
	t.Helper()
	spell := effectstest.HandSpell(me, "Probe Sorcery", "Sorcery", cost)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped cast of %s: %v", cost, err)
	}
}

func tap65Want(t *testing.T, g *game.Game, names []string, ids []uuid.UUID, tapped ...bool) {
	t.Helper()
	for i, name := range names {
		assertTapped(t, g, ids[i], tapped[i], name)
	}
}

// Temur, a stolen Plains beside two Islands, {2}: the Plains and one
// Island pay, and an Island's {U} stays.
func TestTap65StolenPlainsPaysTemursGeneric(t *testing.T) {
	names := []string{"Island", "Island", "Plains"}
	g, me, ids := tap65Board(t, []string{"G", "R", "U"}, names...)
	tap65Cast(t, g, me, "{2}")
	assertTapped(t, g, ids[2], true, "Plains")
	if a, _ := effectstest.AangCardOnBF(g, ids[0]); a.Tapped {
		if b, _ := effectstest.AangCardOnBF(g, ids[1]); b.Tapped {
			t.Fatal("both Islands tapped: the stolen Plains' {W} pays nothing a Temur deck casts, so it pays the generic")
		}
	}
}

// Golgari, Swamp, Forest and a stolen Plains, {1}: the Plains pays and
// both of the deck's colours stay.
func TestTap65StolenPlainsPaysGolgarisOne(t *testing.T) {
	names := []string{"Swamp", "Forest", "Plains"}
	g, me, ids := tap65Board(t, []string{"B", "G"}, names...)
	tap65Cast(t, g, me, "{1}")
	tap65Want(t, g, names, ids, false, false, true)
}

// Azorius, two Islands, a stolen Forest and a Plains, {2}{U}: an Island
// pays the {U}, and the Forest and the other Island the generic. The
// Plains' {W} stays.
func TestTap65StolenForestPaysAzoriusGenericBeforeThePlains(t *testing.T) {
	names := []string{"Island", "Island", "Plains", "Forest"}
	g, me, ids := tap65Board(t, []string{"W", "U"}, names...)
	tap65Cast(t, g, me, "{2}{U}")
	for i, id := range ids {
		c, _ := effectstest.AangCardOnBF(g, id)
		t.Logf("%s tapped=%v", names[i], c.Tapped)
	}
	t.Logf("life %d pool %v", me.Life, me.ManaPool)
	tap65Want(t, g, names, ids, true, true, false, true)
}

// Guard (passes on develop too): Jeskai, Birds of Paradise, a Plains and
// a donated Llanowar Elves, {2}:
// the Plains and the Elves pay. Birds, whose colours are the deck's,
// stays. (With Ancient Tomb beside them for a {4}, Birds is still tapped:
// betterCostedLocked's climb leaves out the Elves first. #8559 says so.)
func TestTap65DonatedElvesPayBeforeBirds(t *testing.T) {
	names := []string{"Birds of Paradise", "Plains", "Llanowar Elves"}
	g, me, ids := tap65Board(t, []string{"R", "U", "W"}, names...)
	tap65Cast(t, g, me, "{2}")
	tap65Want(t, g, names, ids, false, true, true)
}

// Guard: with no commander at all nothing is off-identity, and a {1}
// still taps one basic.
func TestTap65NoCommanderLeavesTheOrderAlone(t *testing.T) {
	names := []string{"Island", "Island", "Plains"}
	g, me, ids := tap65Board(t, nil, names...)
	tap65Cast(t, g, me, "{1}")
	tapped := 0
	for _, id := range ids {
		if c, _ := effectstest.AangCardOnBF(g, id); c.Tapped {
			tapped++
		}
	}
	if tapped != 1 {
		t.Fatalf("%d permanents tapped for {1}, want 1", tapped)
	}
}

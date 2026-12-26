package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_double_counters_8377_test.go — #8377, ADR 0018's
// forty-fourth amendment: "double the number of +1/+1 counters on this
// creature" in a triggered ability (Mossborn Hydra's landfall, Primordial
// Hydra's upkeep) declares its footprint
// (game.FootprintDoubleCountersOnSource), and "this creature enters with
// N counters" replacements say they are EntryOnly, so the check sets them
// aside once the creature is in play. The doubling places its counters
// through the counter replacements (Hardened Scales, Doubling Season), so
// it reads and writes only its own source: beside an item that touches
// neither, the order can't matter.

// t64Hydra puts the named catalog creature onto my battlefield with n
// +1/+1 counters, as it would have entered.
func t64Hydra(t *testing.T, g *game.Game, me *game.Player, name, typeLine string, n int) uuid.UUID {
	t.Helper()
	id := pushByName(t, g, me, name, typeLine)
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
			c.Counters = map[string]int{game.CounterPlusOne: n}
		}
	}
	return id
}

func t64Counters(g *game.Game, id uuid.UUID) int {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.Counters[game.CounterPlusOne]
		}
	}
	return -1
}

func TestSourceDoublingRowsDeclareAFootprint(t *testing.T) {
	for _, name := range []string{"Mossborn Hydra", "Primordial Hydra"} {
		o := effectstest.OracleByName(name)
		if o == "" {
			t.Fatalf("no catalog row for %s", name)
		}
		rows := game.CatalogTriggers(o)
		if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintDoubleCountersOnSource ||
			rows[0].Footprint[0].Counter != game.CounterPlusOne {
			t.Errorf("%s: rows %+v, want one row doubling the +1/+1 counters on its source", name, rows)
		}
	}
}

// The arena's batch shape (seed 64640700, turn 11): Mossborn Hydra's
// landfall beside another landfall that leaves it alone. Rampaging
// Baloths' Beast here: 2 → 4 counters and a Beast, in either order.
func TestMossbornHydraBesideBalothsDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hydra := t64Hydra(t, g, me, "Mossborn Hydra", "Creature — Elemental Hydra", 2)
	pushByName(t, g, me, "Rampaging Baloths", "Creature — Beast")
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if got := t64Counters(g, hydra); got != 4 {
		t.Errorf("Mossborn Hydra has %d counters, want 4", got)
	}
	if got := effectstest.CountOnBattlefield(g, "Beast", me.ID); got != 1 {
		t.Errorf("%d Beasts, want 1", got)
	}
}

// With Hardened Scales, the doubling's counters are one more, whatever the
// order: 2 → 2 + (2 + 1) = 5.
func TestMossbornHydraUnderHardenedScalesDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hydra := t64Hydra(t, g, me, "Mossborn Hydra", "Creature — Elemental Hydra", 2)
	pushByName(t, g, me, "Rampaging Baloths", "Creature — Beast")
	effectstest.SeedReplacementPermanent(g, effectstest.HardenedScalesOracle, "Hardened Scales", me.ID)
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if got := t64Counters(g, hydra); got != 5 {
		t.Errorf("Mossborn Hydra has %d counters, want 5", got)
	}
}

// With Doubling Season: 2 → 2 + 2·2 = 6, and a second Beast.
func TestMossbornHydraUnderDoublingSeasonDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hydra := t64Hydra(t, g, me, "Mossborn Hydra", "Creature — Elemental Hydra", 2)
	pushByName(t, g, me, "Rampaging Baloths", "Creature — Beast")
	effectstest.SeedReplacementPermanent(g, effectstest.DoublingSeasonOracle, "Doubling Season", me.ID)
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if got := t64Counters(g, hydra); got != 6 {
		t.Errorf("Mossborn Hydra has %d counters, want 6", got)
	}
	if got := effectstest.CountOnBattlefield(g, "Beast", me.ID); got != 2 {
		t.Errorf("%d Beasts, want 2", got)
	}
}

// An "enters with counters" self-replacement on a permanent already in
// play is set aside, as a tapland's is (EntryOnly): Storm Entity in play
// beside Baloths' Beast and Tatyova's gain and draw on one land.
func TestStormEntityInPlayIsNotAReactor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	t64Hydra(t, g, me, "Storm Entity", "Creature — Elemental", 2)
	pushByName(t, g, me, "Rampaging Baloths", "Creature — Beast")
	pushByName(t, g, me, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid")
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
}

// The order still shows where it can: under Cathars' Crusade, the Beast
// entering before the doubling puts a counter on the Hydra that the
// doubling then doubles.
func TestMossbornHydraBesideBalothsUnderCatharsCrusadeStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	t64Hydra(t, g, me, "Mossborn Hydra", "Creature — Elemental Hydra", 2)
	pushByName(t, g, me, "Rampaging Baloths", "Creature — Beast")
	effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", effectstest.B04CatharsCrusadeOracle, false)
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if orders, _ := settleSayingYes(t, g); orders == 0 {
		t.Error("Mossborn Hydra beside Baloths under Cathars' Crusade did not ask")
	}
}

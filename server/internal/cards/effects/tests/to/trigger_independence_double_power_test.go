package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_double_power_test.go — #7836. "Double this
// creature's power until end of turn" was a hand-written closure, so
// Devilish Valet's trigger was undescribed and asked to be ordered beside
// every other trigger a creature's entry caused, Boss's Chauffeur's +1/+1
// counter on itself among them. It is now a Do of DoubleThisPower, which
// declares game.FootprintDoubleSourcePower.

func pushNamedCard(t *testing.T, g *game.Game, owner *game.Player, name, typeLine string) uuid.UUID {
	t.Helper()
	o := effectstest.OracleByName(name)
	if o == "" {
		t.Fatalf("no catalog row for %s", name)
	}
	return effectstest.PushCatalogPermanent(g, owner.ID, name, typeLine, o, false)
}

func counterCountOn(g *game.Game, id uuid.UUID, kind string) int {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.Counters[kind]
		}
	}
	return -1
}

func valetPower(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	var p int
	found := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				p, found = c.Effective().Power, true
			}
		}
	})
	if !found {
		t.Fatalf("%s is not on the battlefield", id)
	}
	return p
}

func TestDoubleThisPowerRowsDeclareAFootprint(t *testing.T) {
	for _, name := range []string{"Devilish Valet", "War-Trained Slasher"} {
		rows := game.CatalogTriggers(effectstest.OracleByName(name))
		if len(rows) != 1 {
			t.Fatalf("%s: %d triggered rows, want 1", name, len(rows))
		}
		if fp := rows[0].Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintDoubleSourcePower {
			t.Errorf("%s: footprint %+v, want one double-source-power step", name, fp)
		}
	}
}

// The arena's batch (#7836): a creature enters under Devilish Valet and
// Boss's Chauffeur. Valet doubles its own power and Chauffeur puts a
// counter on itself: different objects, so no prompt.
func TestValetBesideChauffeurDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	valet := pushNamedCard(t, g, me, "Devilish Valet", "Creature — Devil Warlock")
	chauffeur := pushNamedCard(t, g, me, "Boss's Chauffeur", "Creature — Elf Citizen")
	power := valetPower(t, g, valet)
	counters := counterCountOn(g, chauffeur, game.CounterPlusOne)

	effectstest.B20CastCreature(t, g, me, "Walking Corpse", "Creature — Zombie", "", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Valet and Chauffeur asked for an order (why %q)", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := valetPower(t, g, valet); got != 2*power {
		t.Errorf("Valet's power %d, want %d", got, 2*power)
	}
	if got := counterCountOn(g, chauffeur, game.CounterPlusOne) - counters; got != 1 {
		t.Errorf("Chauffeur got %d counters, want 1", got)
	}
}

// One creature that both doubles its power and puts a +1/+1 counter on
// itself off the same entry: the order changes its power, so it asks.
func TestDoublingBesideACounterOnTheSameCreatureStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Double Power Probe", "Creature — Devil", effectstest.DoublePowerAndCounterProbe, false)
	effectstest.B20CastCreature(t, g, me, "Walking Corpse", "Creature — Zombie", "", 2, 2)
	if effectstest.SettleUntilOrderPrompt(t, g) == nil {
		t.Fatal("a double and a counter on one creature went on with no prompt")
	}
}

// "Enters with N +1/+1 counters" applies only to its own entry, so on a
// creature in play it reacts to nothing: Tatyova and Tireless
// Provisioner's landfall pair (a Treasure is a zone move) beside Kalonian
// Hydra goes on with no prompt. Before #7836 the replacement wasn't
// declared EntryOnly, so the check read it as reacting to every zone move.
func TestAnEntersWithCountersCreatureInPlayIsNotAReactor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	landfallBoard(t, g, me)
	pushNamedCard(t, g, me, "Kalonian Hydra", "Creature — Hydra")
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Tatyova and Provisioner asked beside Kalonian Hydra (why %q)", ch.TriggerOrderWhy)
	}
}

func TestEntersWithCountersRowsAreEntryOnly(t *testing.T) {
	for _, name := range []string{"Kalonian Hydra", "Boss's Chauffeur"} {
		rs := game.CatalogReplacements(effectstest.OracleByName(name))
		if len(rs) == 0 {
			t.Fatalf("%s: no replacements", name)
		}
		for i, r := range rs {
			if !r.EntryOnly {
				t.Errorf("%s replacement %d is not EntryOnly", name, i)
			}
		}
	}
}

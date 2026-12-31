package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_team_pump_8757_test.go — #8757: "creatures you
// control get +N/+M until end of turn" written as
// Do(BoostUntilEOT{Match: …}) declared no footprint, so Canyon Jerboa's
// landfall asked "The game can't yet compare Canyon Jerboa's trigger with
// the others" beside every other landfall row. The rows whose Match is
// "creatures you control" are Do(PumpEachCreatureYouControl{…}) now, which
// declares game.FootprintPumpEachCreature.

func TestTeamPumpRowsDeclareAPumpOfEachCreature(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range []string{"Canyon Jerboa", "Wildfire Elemental", "Zhao, Ruthless Admiral", "Strongarm Monk", "Master of Barbs"} {
		o := effectstest.OracleByName(name)
		if o == "" {
			t.Errorf("no catalog row for %s", name)
			continue
		}
		found := false
		for _, r := range game.CatalogTriggers(o) {
			for _, s := range r.Footprint {
				if s.Kind == game.FootprintPumpEachCreature {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s: no row declares FootprintPumpEachCreature", name)
		}
	}
}

// jerboaLandDrop8757 is Canyon Jerboa and the landfall rows named under the
// active player, in their main phase, with nothing waiting. It returns
// Jerboa.
func jerboaLandDrop8757(t *testing.T, others ...[2]string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	jerboa := pushLandfallCard(t, g, me, "Canyon Jerboa", "Creature — Mouse")
	for _, o := range others {
		pushLandfallCard(t, g, me, o[0], o[1])
	}
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	return g, me, jerboa
}

// Courser's life gain touches no creature: no prompt, and both resolve.
func TestCanyonJerboaBesideCourserDoesNotAsk(t *testing.T) {
	g, me, jerboa := jerboaLandDrop8757(t, [2]string{"Courser of Kruphix", "Enchantment Creature — Centaur"})
	life, power := me.Life, effectstest.EffectivePower(t, g, jerboa)
	playAForest(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want Courser's +1", life, me.Life)
	}
	if got := effectstest.EffectivePower(t, g, jerboa); got != power+1 {
		t.Errorf("Jerboa's power %d → %d, want its own +1/+1", power, got)
	}
}

// Steppe Lynx pumps only itself, and Jerboa pumps it too: two pumps of one
// creature add the same whichever comes first (pumpsCommuteOn), so there
// is no prompt.
func TestCanyonJerboaBesideSteppeLynxDoesNotAsk(t *testing.T) {
	g, _, _ := jerboaLandDrop8757(t, [2]string{"Steppe Lynx", "Creature — Cat"})
	playAForest(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
}

// Where the order shows, it still asks, and not as an undescribed row:
// Avenger of Zendikar's counters go on a Plant Jerboa also pumps, and
// Khalni Garden's Plant is pumped only if it enters first.
func TestCanyonJerboaStillAsksWhereTheOrderShows(t *testing.T) {
	parallelUnlessRace(t)
	t.Run("Avenger of Zendikar with a Plant", func(t *testing.T) {
		g, me, _ := jerboaLandDrop8757(t, [2]string{"Avenger of Zendikar", "Creature — Elemental"})
		effectstest.B21Push(g, me.ID, "Plant", "Token Creature — Plant", "", 0, 1)
		playAForest(t, g)
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if ch == nil {
			t.Fatal("Jerboa beside Avenger's counters on a Plant did not ask")
		}
		if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
			t.Errorf("asked as undescribed: %q", ch.TriggerOrderWhy)
		}
	})
	t.Run("Khalni Garden's Plant", func(t *testing.T) {
		g, _, _ := jerboaLandDrop8757(t)
		effectstest.B31PlayLand(t, g, "Khalni Garden", "Land", effectstest.OracleByName("Khalni Garden"))
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if ch == nil {
			t.Fatal("Jerboa beside a new Plant did not ask")
		}
		if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
			t.Errorf("asked as undescribed: %q", ch.TriggerOrderWhy)
		}
	})
}

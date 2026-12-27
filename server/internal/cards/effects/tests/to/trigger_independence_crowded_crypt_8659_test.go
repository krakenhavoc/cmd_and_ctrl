package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_crowded_crypt_8659_test.go — #8659 (data122,
// seed 12220000): Crowded Crypt's "whenever a creature you control dies,
// put a corpse counter on this artifact" is a declared CounterOnThis step,
// so its trigger is compared with the rest of a death batch instead of
// always asking.

const crowdedCrypt8659Oracle = "25712827-626a-484d-bc52-f3bd6087857f"

// A creature dies beside Crowded Crypt and Zulaport Cutthroat: the counter
// and the drain touch nothing the other reads, so nothing is asked, and
// both happen.
func TestCrowdedCryptCounterBesideADrainDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	crypt := effectstest.PushCatalogPermanent(g, me.ID, "Crowded Crypt", "Artifact", crowdedCrypt8659Oracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	bear := effectstest.PushBattlefieldCreature(g, me.ID)
	life := opp.Life
	effectstest.DestroyNow(t, g, bear)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	c, ok := g.LookupCardForEffect(crypt)
	if !ok || c.Counters["corpse"] != 1 {
		t.Errorf("Crowded Crypt has %d corpse counters, want 1", c.Counters["corpse"])
	}
	if opp.Life != life-1 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-1)
	}
}

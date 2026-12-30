package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_oran_rief_hydra_8724_test.go — #8724: Oran-Rief
// Hydra's landfall ("put a +1/+1 counter on this creature. If that land is
// a Forest, put two +1/+1 counters on this creature instead.") was a
// closure, so beside every other landfall trigger the prompt asked "The
// game can't yet compare Oran-Rief Hydra's trigger with the others". It is
// now an IfElse over the entered land's subtype (EnteredHasSubtype), then
// a counter on itself.

const t8724HydraOracle = "1b065a17-14a4-433f-a6c8-2c8212f505c7"

func TestOranRiefHydraBesideAGainOrATokenDoesNotAsk(t *testing.T) {
	for _, land := range []struct {
		name, typeLine string
		want           int
	}{
		{"Forest", "Basic Land — Forest", 2},
		{"Island", "Basic Land — Island", 1},
	} {
		for _, other := range [][3]string{t83Courser, t83Baloths} {
			t.Run(land.name+" beside "+other[0], func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				hydra := effectstest.PushCatalogPermanent(g, me.ID, "Oran-Rief Hydra", "Creature — Hydra", t8724HydraOracle, false)
				effectstest.PushCatalogPermanent(g, me.ID, other[0], other[1], other[2], false)
				effectstest.ToMain(t, g)
				effectstest.B34LandEntersByEffect(t, g, me, land.name, land.typeLine)
				if ch := t61Settle(t, g); ch != nil {
					t.Fatalf("asked: %q", ch.TriggerOrderWhy)
				}
				if got := effectstest.PlusOneCounters(g, hydra); got != land.want {
					t.Errorf("the Hydra has %d +1/+1 counters after a %s, want %d", got, land.name, land.want)
				}
			})
		}
	}
}

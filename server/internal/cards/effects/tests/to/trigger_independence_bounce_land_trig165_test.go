package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_bounce_land_trig165_test.go — #10049's "filters
// not declared" rows (trig154's audit): Blood Artist at 154003 T6 and
// Morbid Opportunist at 154001 T6 asked beside Simic Growth Chamber
// returning a land, and Plague Belcher's "another Zombie you control
// dies" is the same filter. A land returned to hand isn't a creature
// dying (CR 700.4), and since #10017 the bounce land's step says the land
// isn't a creature, so a row that declares LeaveWatch.Creature is set
// aside. Plague Belcher declares it since #10050 (trig165-1).
func TestDiesRowsBesideABounceLandDoNotAsk(t *testing.T) {
	for _, name := range []string{"Blood Artist", "Morbid Opportunist", "Plague Belcher"} {
		t.Run(name, func(t *testing.T) {
			registerLandfallGainTrig153(t)
			g := effectstest.NewCatalogGame(t)
			orderPromptsTrig153(g)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.PushCatalogPermanent(g, me.ID, name, "Creature — Zombie", effectstest.OracleByName(name), false)
			effectstest.PushCatalogPermanent(g, me.ID, "Landfall Gainer", "Enchantment", landfallGainTrig153, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
			effectstest.B13PlayAs(t, g, g.Turn.ActiveSeat, "Simic Growth Chamber", "Land", effectstest.OracleByName("Simic Growth Chamber"))
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
		})
	}
}

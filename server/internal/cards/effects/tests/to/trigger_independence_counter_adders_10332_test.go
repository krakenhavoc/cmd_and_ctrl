package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_counter_adders_10332_test.go — #10332 (trig200,
// seeds 200108 turn 16 and 200200 turn 7): Ozolith, the Shattered Spire's
// and Benevolent Hydra's "that many plus one" +1/+1 counters were read as
// reactors, so a batch that put a counter on a creature asked "Ozolith
// watches counters being put on permanents". Both are Hardened Scales'
// ModifyAdd(1) on the one placement they replace, and now declare
// ScalesOnly (#8095), so the check reads past them.

func TestCounterAddersBesideManagorgerAndPyromancerDoNotAsk(t *testing.T) {
	for _, c := range []struct{ name, typeLine string }{
		{"Ozolith, the Shattered Spire", "Legendary Artifact"},
		{"Benevolent Hydra", "Creature — Hydra"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			for _, p := range g.Seats {
				p.TriggerOrder = game.TriggerOrderWhenItMatters
			}
			effectstest.AdvanceToMain(t, g)
			pushScaler(g, me.ID, effectstest.OracleByName(c.name), c.name, c.typeLine)
			hydra := effectstest.PushCatalogPermanent(g, me.ID, "Managorger Hydra", "Creature — Hydra", effectstest.OracleByName("Managorger Hydra"), false)
			effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
			effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if n := effectstest.FindBattlefieldCardForTest(g, hydra).Counters[game.CounterPlusOne]; n != 2 {
				t.Errorf("Managorger Hydra has %d +1/+1 counters, want 2 (one, plus one)", n)
			}
			if n := len(effectstest.BattlefieldIDsNamed(g, "Elemental")); n != 1 {
				t.Errorf("%d Elementals, want 1", n)
			}
		})
	}
}

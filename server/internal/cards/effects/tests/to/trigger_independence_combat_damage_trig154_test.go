package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_combat_damage_trig154_test.go — trig154's audit:
// Sharding Sphinx's "whenever an artifact creature you control deals
// combat damage to a player" declared no combat-only filter, so a batch
// of Electrostatic Field's pings asked "Sharding Sphinx watches damage"
// (seed 154200, turn 9). #8627's probe dealt damage from no artifact
// creature, so it never judged the rows that ask for one; it does now,
// and found six more.

var artifactCombatDamageRowsTrig154 = map[string]string{
	"Sharding Sphinx":            "9ebc0144-fc45-4de7-b3d8-ef8cf2e211ae",
	"Aya of Alexandria":          "27b690f2-d7ce-43b6-8e8b-98a8ffe487bb",
	"Pia Nalaar, Chief Mechanic": "31cb87bf-1020-4fd5-95f7-8ecb197d823b",
	"Jurati, Cordial Queen":      "4dc4c8a3-17d6-4c2d-bcbf-9cebf261eda6",
	"Virulent Silencer":          "7d70a2f4-92cb-40c3-9e5a-f6c57d4a64c2",
	"Research Thief":             "ba5055ce-6809-47a4-bee6-fb97a5b60f8a",
	"Wistful Puppeteer":          "ef833511-08a4-4b65-8145-28a3eb205204",
}

// Each of the seven declares its combat-only filter.
func TestArtifactCombatDamageRowsDeclareTheirFilterTrig154(t *testing.T) {
	for name, oracle := range artifactCombatDamageRowsTrig154 {
		found := false
		for _, r := range game.CatalogTriggers(oracle) {
			found = found || r.DamageWatch.CombatOnly
		}
		if !found {
			t.Errorf("%s: no row declares a combat-only damage watch", name)
		}
	}
}

// Two pings off one entry (Impact Tremors beside Molten Gatekeeper)
// beside an opponent's seven watchers: none of them sees noncombat
// damage, so the batch doesn't ask, and both pings land. On the base it
// asked "Sharding Sphinx watches damage."
func TestArtifactCombatDamageWatchersBesidePingersDoNotAskTrig154(t *testing.T) {
	oracles := make([]string, 0, len(artifactCombatDamageRowsTrig154))
	for _, o := range artifactCombatDamageRowsTrig154 {
		oracles = append(oracles, o)
	}
	g, me := pingersBeside8177(t, oracles...)
	before := make([]int, len(g.Seats))
	for i, p := range g.Seats {
		before[i] = p.Life
	}
	effectstest.B20CastCreature(t, g, me, "Walking Corpse", "Creature — Zombie", "", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	for i, p := range g.Seats {
		want := before[i]
		if p.ID != me.ID {
			want -= 2
		}
		if p.Life != want {
			t.Errorf("seat %d life %d → %d, want %d", i, before[i], p.Life, want)
		}
	}
}

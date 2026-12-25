package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap39_heartbeat_test.go — tap39 (#8059): under Heartbeat of Spring a
// basic makes two mana and Simic Growth Chamber three. The planner paid
// three-mana costs with an Island and a Forest (four mana, one floated)
// where the Chamber alone pays exactly.

const tap39HeartbeatOracle = "f15911a5-f597-452e-a015-b115339f28fc"

func tap39HeartbeatBoard(t *testing.T) (g *game.Game, me *game.Player, chamber uuid.UUID, basics []uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Heartbeat of Spring", "Enchantment", tap39HeartbeatOracle, false)
	chamber = effectstest.PushCatalogPermanent(g, me.ID, "Simic Growth Chamber", "Land", effectstest.B02SimicGrowthChamberOracle, false)
	for i := 0; i < 2; i++ {
		basics = append(basics, effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false))
		basics = append(basics, effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false))
	}
	return g, me, chamber, basics
}

// Seed 3939004 (tap39, the GU deck against Heartbeat of Spring, turn 38):
// a {3} from Simic Growth Chamber and Islands and Forests. The engine
// tapped an Island and a Forest (four mana) and floated one; the Chamber
// pays {3} alone, taps one land and keeps both basics.
func TestAutoTapHeartbeatPaysThreeWithTheBounceLandAlone(t *testing.T) {
	for _, cost := range []string{"{3}", "{1}{G/U}{G/U}", "{2}{G/U}"} {
		t.Run(cost, func(t *testing.T) {
			g, me, chamber, basics := tap39HeartbeatBoard(t)
			id := effectstest.PushHandCardWithManaCost(me, "Spell "+cost, "Sorcery", cost)
			if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
				t.Fatalf("auto-tapped %s: %v", cost, err)
			}
			assertTapped(t, g, chamber, true, "Simic Growth Chamber")
			for _, b := range basics {
				assertTapped(t, g, b, false, "a basic")
			}
			if n := me.ManaPool.Total(); n != 0 {
				t.Errorf("%d mana floating, want none", n)
			}
		})
	}
}

// The guard: {4} is paid exactly by an Island and a Forest, so nothing
// overshoots, the swap never runs, and the Chamber stays untapped.
func TestAutoTapHeartbeatStillPaysFourWithTwoBasics(t *testing.T) {
	g, me, chamber, _ := tap39HeartbeatBoard(t)
	id := effectstest.PushHandCardWithManaCost(me, "Spell {4}", "Sorcery", "{4}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped {4}: %v", err)
	}
	assertTapped(t, g, chamber, false, "Simic Growth Chamber")
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none", n)
	}
}

package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_gleeful_arsonist_8680_test.go — #8680 (data124, seeds
// 12240700 r6 and 12240603 r7): Gleeful Arsonist's "damage equal to its
// power to that player" was a closure, so every cast batch it was in asked
// "The game can't yet compare Gleeful Arsonist's trigger with the others".
// It is FootprintDamageCaster with AmountFromSourcePower now: beside
// another trigger that only hurts the caster it doesn't ask. Beside one that
// changes the Arsonist's power it still asks
// (game/caster_damage_by_power_8680_test.go).

const i8680Arsonist = "9025b3ce-f6ae-431d-9eb5-02d713b8c9b8"

// arsonistBoard puts the Arsonist and the named catalog cards under the
// second seat, every seat on "when it matters", in my main phase.
func arsonistBoard(t *testing.T, names ...string) (g *game.Game, me, opp *game.Player) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, opp.ID, "Gleeful Arsonist", "Creature — Human Wizard", i8680Arsonist, false)
	for _, n := range names {
		typ := types8833a[n]
		if typ == "" {
			typ = "Creature — Human Wizard"
		}
		o := effectstest.OracleByName(n)
		if o == "" {
			t.Fatalf("no catalog row for %s", n)
		}
		effectstest.PushCatalogPermanent(g, opp.ID, n, typ, o, false)
	}
	return g, me, opp
}

// I cast Divination: Pyrostatic Pillar's 2 and the Arsonist's 1 both hit me,
// in either order.
func TestGleefulArsonistBesidePyrostaticPillarDoesNotAsk(t *testing.T) {
	g, me, _ := arsonistBoard(t, "Pyrostatic Pillar")
	life := me.Life
	if asked := cast8833(t, g, me, "Sorcery"); asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if me.Life != life-3 {
		t.Errorf("life %d → %d, want 3 damage", life, me.Life)
	}
}

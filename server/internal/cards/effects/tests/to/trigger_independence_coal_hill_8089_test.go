package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_coal_hill_8089_test.go — #8089: Coal Hill School's
// "whenever a player casts a historic spell, that player draws a card"
// declared no footprint, so an artifact cast beside Vedalken Archmage's
// "whenever you cast an artifact spell, draw a card" asked for the order
// of two draws for the same player (trig51 saw the shape beside Mesa
// Enchantress's draw, seed 5151104 T9).

// coalHillArtifactCast casts an artifact under Coal Hill School with
// Vedalken Archmage on the planar controller's side: two draws for that
// player, one from the plane and one from the Archmage.
func coalHillArtifactCast(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Vedalken Archmage", "Creature — Vedalken Wizard", effectstest.B29VedalkenArchmageOracle, false)
	effectstest.CastCatalogSpell(t, g, "Test Bauble", "Artifact", "", nil)
}

func TestCoalHillSchoolDrawBesideAnotherDrawDoesNotAsk(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, effectstest.PlaneCoalHillSchool)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	coalHillArtifactCast(t, g, me)
	if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 1 {
		t.Fatalf("%d Coal Hill School triggers on the stack, want 1", n)
	}
	before := me.Hand.Size()
	for i := 0; i < 3; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := me.Hand.Size() - before; got != 2 {
		t.Errorf("the caster drew %d, want 2", got)
	}
}

// A draw watcher on the board reacts between the draws, and a caster
// who would draw from an empty library could leave the game partway
// through: both keep the prompt.
func TestCoalHillSchoolDrawStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me, opp *game.Player)
	}{
		// Kederekt Parasite's damage is a closure, so the check can't
		// read the triggers it would add as items of the batch (#8152).
		{"Kederekt Parasite watches the draws", func(g *game.Game, _, opp *game.Player) {
			effectstest.PushCatalogPermanent(g, opp.ID, "Kederekt Parasite", "Creature — Horror", effectstest.OracleByName("Kederekt Parasite"), false)
		}},
		{"the caster's library is empty", func(g *game.Game, me, _ *game.Player) {
			me.Library.Cards = nil
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, _ := effectstest.NewPlaneGame(t, effectstest.PlaneCoalHillSchool)
			effectstest.AdvanceToMain(t, g)
			me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
			c.setup(g, me, opp)
			coalHillArtifactCast(t, g, me)
			ch := effectstest.TriggerOrderPromptFor(g, me.ID)
			if ch == nil {
				t.Fatal("no prompt, want one")
			}
			t.Logf("%q", ch.TriggerOrderWhy)
		})
	}
}

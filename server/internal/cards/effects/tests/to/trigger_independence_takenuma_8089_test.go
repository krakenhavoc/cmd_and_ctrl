package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_takenuma_8089_test.go — #8089: Takenuma's
// "whenever a creature leaves the battlefield, its controller draws a
// card" declared no footprint, so a wipe under it asked for the order of
// ten draws that can't change anything by their order.

var takenuma8089 = effectstest.PlaneFixture{Oracle: "de53c948-b371-4f79-a965-33c44d0b44de", Name: "Takenuma", TypeLine: "Plane — Kamigawa"}

// takenumaWipe puts Zulaport Cutthroat and two more creatures under the
// planar controller and one under an opponent onto the battlefield and
// destroys all four at once: four Takenuma draws beside three Zulaport
// drains.
func takenumaWipe(t *testing.T, g *game.Game, me, opp *game.Player) {
	t.Helper()
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	ids := []uuid.UUID{
		effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false),
		effectstest.PushVanillaCreature(g, me.ID, "Mine A", 1, 1),
		effectstest.PushVanillaCreature(g, me.ID, "Mine B", 2, 2),
		effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 3, 3),
	}
	g.WithWriteLock(func() {
		if n := g.DestroyPermanentsForEffect(ids); n != 4 {
			t.Fatalf("destroyed %d, want 4", n)
		}
	})
	g.RunStateChecksForTest()
}

func TestTakenumaDrawsAfterAWipeDoNotAsk(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, takenuma8089)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine, theirs := len(me.Hand.Cards), len(opp.Hand.Cards)
	takenumaWipe(t, g, me, opp)
	if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if n := effectstest.ItemsFromPlane(g, effectstest.PlaneID(g, takenuma8089.Oracle)); n != 4 {
		t.Fatalf("%d Takenuma triggers on the stack, want 4", n)
	}
	life := opp.Life
	for i := 0; i < 7; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := len(me.Hand.Cards) - mine; got != 3 {
		t.Errorf("the planar controller drew %d, want 3", got)
	}
	if opp.Life != life-3 {
		t.Errorf("the opponent is at %d, want %d after three Zulaport drains", opp.Life, life-3)
	}
	if got := len(opp.Hand.Cards) - theirs; got != 1 {
		t.Errorf("the opponent drew %d, want 1", got)
	}
}

// A draw watcher on the board reacts between the draws, and a player who
// would draw from an empty library could leave the game partway through:
// both keep the prompt.
func TestTakenumaDrawsStillAskWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me, opp *game.Player)
	}{
		// Kederekt Parasite's damage is a closure, so the check can't
		// read the triggers it would add as items of the batch (#8152).
		{"Kederekt Parasite watches the opponent's draw", func(g *game.Game, me, _ *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Kederekt Parasite", "Creature — Horror", effectstest.OracleByName("Kederekt Parasite"), false)
		}},
		{"the opponent's library is empty", func(g *game.Game, _, opp *game.Player) {
			opp.Library.Cards = nil
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, _ := effectstest.NewPlaneGame(t, takenuma8089)
			effectstest.AdvanceToMain(t, g)
			me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
			c.setup(g, me, opp)
			takenumaWipe(t, g, me, opp)
			ch := effectstest.TriggerOrderPromptFor(g, me.ID)
			if ch == nil {
				t.Fatal("no prompt, want one")
			}
			t.Logf("%q", ch.TriggerOrderWhy)
		})
	}
}

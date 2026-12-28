package teststo

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_kitchen_8746_test.go — #8746: Asmoranomardicadaistinaculdacar's
// Kitchen's chaos row ("you may sacrifice any number of artifacts or
// creatures. Draw that many cards and lose that much life.") was a closure
// with no footprint, so every chaos roll beside Mycosynthwave asked "The
// game can't yet compare Asmoranomardicadaistinaculdacar's Kitchen's
// trigger with the others" (trig104's data117 replay, game 11710704). It
// now declares game.FootprintSacrificeAnyDrawAndLose: a pick made as it
// resolves among its controller's artifacts and creatures, then a draw and
// a loss of that many.

var (
	kitchen8746       = effectstest.PlaneFixture{Oracle: "1d2bad25-dbe3-4b51-a78b-4a95dd5669fe", Name: "Asmoranomardicadaistinaculdacar's Kitchen", TypeLine: "Plane — Hell"}
	mycosynthwave8746 = effectstest.PlaneFixture{Oracle: mycosynthwave8581, Name: "Mycosynthwave", TypeLine: "Plane — Secret Lair"}
	panopticon8746    = effectstest.PlaneFixture{Oracle: "cd8ce6f1-9753-40a7-a625-5ed63c15c29e", Name: "Panopticon", TypeLine: "Plane — Mirrodin"}
	matrixOfTime8746  = effectstest.PlaneFixture{Oracle: "ed44d47b-2eea-4cb2-a091-07583bdf390f", Name: "The Matrix of Time", TypeLine: "Plane — Gallifrey"}
)

func TestKitchenChaosDeclaresItsFootprint(t *testing.T) {
	for _, r := range game.CatalogTriggers(kitchen8746.Oracle) {
		if len(r.Footprint) == 1 && r.Footprint[0].Kind == game.FootprintSacrificeAnyDrawAndLose {
			return
		}
	}
	t.Fatal("no Kitchen row declares FootprintSacrificeAnyDrawAndLose alone")
}

// kitchenChaos8746 is a Planechase game with the Kitchen face up and, as a
// second face-up plane under the same planar controller, other (as
// Spatial Merging leaves two), every seat on "when it
// matters", a 2/2 of the planar controller's on the battlefield, and the
// planar die's chaos face rolled.
func kitchenChaos8746(t *testing.T, other effectstest.PlaneFixture) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, kitchen8746)
	effectstest.AdvanceToMain(t, g)
	return kitchenChaosOn8746(t, g, other)
}

// kitchenChaosOn8746 is kitchenChaos8746 on a Kitchen game already in its
// main phase.
func kitchenChaosOn8746(t *testing.T, g *game.Game, other effectstest.PlaneFixture) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	if other.Oracle != "" {
		g.WithWriteLock(func() {
			c := game.NewCard(other.Name, me.ID)
			c.OracleID = other.Oracle
			c.TypeLine = other.TypeLine
			c.Layout = "planar"
			c.Controller = me.ID
			c.EnteredBattlefieldAt = time.Now().UnixNano()
			g.PlanarFaceUp.PushTop(c)
		})
		g.BumpLayerVersionForTest()
	}
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	seq := g.LastEventSeq() + 1
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: me.ID, Sides: 6, PlanarFace: game.PlanarFaceChaos, BatchSeq: seq})
	})
	g.RunStateChecksForTest()
	return g, me, bear
}

// Mycosynthwave's promise is read only at the next cast, and the Kitchen's
// sacrifice, draw and loss touch nothing it reads; Mycosynthwave shows the
// Kitchen's controller nothing before they pick. No prompt, and both
// resolve: the Bear sacrificed, a card drawn, a life lost, the promise
// granted.
func TestKitchenChaosBesideMycosynthwaveDoesNotAsk(t *testing.T) {
	g, me, bear := kitchenChaos8746(t, mycosynthwave8746)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	hand, life := len(me.Hand.Cards), me.Life
	for i := 0; i < 16; i++ {
		if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID); p != nil {
			if err := g.ResolveOwnPermanents(p.ID, me.ID, []uuid.UUID{bear}); err != nil {
				t.Fatalf("ResolveOwnPermanents: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingChoices) == 0 {
			break
		}
		if err := g.PassPriority(); err != nil && !strings.Contains(err.Error(), "pending") {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if z := g.FindCardZoneForEffect(bear); z == nil || z.Kind != game.ZoneGraveyard {
		t.Errorf("the Bear is in %v, want the graveyard", z)
	}
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand %d → %d, want one card drawn", hand, got)
	}
	if me.Life != life-1 {
		t.Errorf("life %d → %d, want one lost", life, me.Life)
	}
	promised := false
	for _, s := range me.Statics {
		if s.NextSpell.Active && s.NextSpell.AffinityFor == "Artifact" {
			promised = true
		}
	}
	if !promised {
		t.Error("no affinity-for-artifacts promise for the next spell")
	}
}

// Where the order shows, it still asks, and for a reason other than an
// undescribed row: Panopticon's draw shows the Kitchen's controller a card
// before they pick, and The Matrix of Time's Treasures are artifacts the
// Kitchen can sacrifice only if they come first.
func TestKitchenChaosStillAsksWhereTheOrderShows(t *testing.T) {
	for _, other := range []effectstest.PlaneFixture{panopticon8746, matrixOfTime8746} {
		t.Run(other.Name, func(t *testing.T) {
			g, _, _ := kitchenChaos8746(t, other)
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch == nil {
				t.Fatalf("the Kitchen beside %s did not ask", other.Name)
			}
			if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
				t.Errorf("asked as undescribed: %q", ch.TriggerOrderWhy)
			}
		})
	}
}

// A "whenever a creature dies" watcher on the board sees the Kitchen's
// sacrifice: its trigger lands above Mycosynthwave's item only if the
// Kitchen resolves first, so the batch still asks.
func TestKitchenChaosBesideADeathWatcherStillAsks(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, kitchen8746)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	g2, _, _ := kitchenChaosOn8746(t, g, mycosynthwave8746)
	ch := effectstest.SettleUntilOrderPrompt(t, g2)
	if ch == nil {
		t.Fatal("the Kitchen beside Mycosynthwave with Blood Artist out did not ask")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked as undescribed: %q", ch.TriggerOrderWhy)
	}
}

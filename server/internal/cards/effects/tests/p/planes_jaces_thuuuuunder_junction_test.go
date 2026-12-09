package testsp

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

var jacesThunderJunction = effectstest.PlaneFixture{Oracle: "696d5111-6549-4155-a79a-5d72a70f1174", Name: "Jace's Thuuuuunder Junction", TypeLine: "Plane — Thunder Junction"}

const jacesThunderJunctionBolt = "4457ed35-7c10-48c8-9776-456485fdf070" // Lightning Bolt

func TestJacesThunderJunctionIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, jacesThunderJunction)
}

func jacesCounters(g *game.Game, id uuid.UUID) int {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.Counters["+1/+1"]
		}
	}
	return -1
}

// Planeswalking here exiles every outlaw, whoever controls it, linked to the
// plane; chaos puts 1 counter plus one for each such outlaw card on each
// creature its controller controls; the outlaws come back when the game
// leaves the plane.
func TestJacesThunderJunctionExilesOutlawsAndCountsThem(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, jacesThunderJunction)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	rogue := effectstest.B12Creature(g, me.ID, "My Rogue", "Creature — Human Rogue", 2, 2)
	pirate := effectstest.B12Creature(g, opp.ID, "Their Pirate", "Creature — Orc Pirate", 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirBear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)

	planeswalkToPlane(t, g, jacesThunderJunction.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rogue) || g.Battlefield.Contains(pirate) || !g.Exile.Contains(rogue) || !g.Exile.Contains(pirate) {
		t.Fatal("the outlaws were not exiled when the game planeswalked here")
	}
	if !g.Battlefield.Contains(bear) || !g.Battlefield.Contains(theirBear) {
		t.Fatal("a creature that is not an outlaw was exiled")
	}

	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := jacesCounters(g, bear); n != 3 {
		t.Errorf("my Bear has %d +1/+1 counters after chaos with two outlaws exiled, want 3", n)
	}
	if n := jacesCounters(g, theirBear); n != 0 {
		t.Errorf("an opponent's Bear has %d counters, want 0", n)
	}

	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Exile.Contains(rogue) || g.Exile.Contains(pirate) {
		t.Fatal("the outlaws stayed in exile after the game left the plane")
	}
	onField := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "My Rogue" || c.Name == "Their Pirate" {
			onField++
		}
	}
	if onField != 2 {
		t.Errorf("%d outlaws returned to the battlefield, want 2", onField)
	}
}

// Players can't commit crimes: Lightning Bolt can't be cast at an opponent or
// an opponent's creature while the plane is face up, and can once it is gone.
func TestJacesThunderJunctionPlayersCantCommitCrimes(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, jacesThunderJunction)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	planeswalkToPlane(t, g, jacesThunderJunction.Oracle)
	effectstest.PassPriorityAroundTable(t, g)

	for _, at := range []game.TargetRef{effectstest.CardRef(theirs), {Kind: game.TargetPlayer, ID: opp.ID}} {
		if err := effectstest.CastCatalogSpellErr(t, g, "Lightning Bolt", "Instant", jacesThunderJunctionBolt, []game.TargetRef{at}); !errors.Is(err, game.ErrIllegalTarget) {
			t.Fatalf("Lightning Bolt at %v under the plane: got %v, want ErrIllegalTarget", at, err)
		}
	}
	if err := effectstest.CastCatalogSpellErr(t, g, "Lightning Bolt", "Instant", jacesThunderJunctionBolt, []game.TargetRef{effectstest.CardRef(mine)}); err != nil {
		t.Fatalf("Lightning Bolt at my own Bear: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.CastCatalogSpellErr(t, g, "Lightning Bolt", "Instant", jacesThunderJunctionBolt, []game.TargetRef{effectstest.CardRef(theirs)}); err != nil {
		t.Fatalf("Lightning Bolt at their Bear once the plane is gone: %v", err)
	}
}

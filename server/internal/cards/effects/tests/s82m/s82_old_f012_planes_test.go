package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f012_planes_test.go — Unknown Event planes, gap7 batch f012 (#6479, S82).

var (
	f012Oteclan = effectstest.PlaneFixture{Oracle: "24b2ba5b-c1cb-4c73-89bf-94d47f468622", Name: "Oteclán", TypeLine: "Plane — Ixalan"}
	f012Grand   = effectstest.PlaneFixture{Oracle: "6515e8d6-26ff-4716-a62d-a5847d0933e7", Name: "Ghirapur Grand Prix", TypeLine: "Plane — Avishkar"}
	f012Pursued = effectstest.PlaneFixture{Oracle: "d5b01af8-c1b4-41b9-83f6-6d51258dc96d", Name: "Pursued by Something", TypeLine: "Plane — Duskmourn"}
)

func f012Chaos(t *testing.T, g *game.Game, roller uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
}

func f012Walk(t *testing.T, g *game.Game, oracle string) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat].ID
	g.WithWriteLock(func() {
		if _, ok := effectstest.FaceUpPlane(g, oracle); ok {
			if err := g.PlaneswalkForEffect(me); err != nil {
				t.Fatalf("PlaneswalkForEffect: %v", err)
			}
		}
		c, err := g.PlanarDeck.Remove(effectstest.PlaneID(g, oracle))
		if err != nil {
			t.Fatalf("plane %s is not in the planar deck: %v", oracle, err)
		}
		g.PlanarDeck.PushTop(c)
		if err := g.PlaneswalkForEffect(me); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
}

func TestF012AllRegisteredFull(t *testing.T) {
	for _, p := range []effectstest.PlaneFixture{f012Oteclan, f012Grand, f012Pursued} {
		spec, ok := effects.Lookup(p.Oracle)
		if !ok {
			t.Errorf("%s is not registered", p.Name)
			continue
		}
		if spec.Name != p.Name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", p.Name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF012OteclanMakesChaosEnsueAndChaosDiscovers(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f012Oteclan)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	// Discover 3 exiles from the top until a nonland card with mana value 3 or
	// less: a land first, then a creature.
	bear := effectstest.DiscoverLibraryCard(me.ID, "Library Bear", "Creature — Bear", "{1}{G}")
	bear.Power, bear.Toughness = 2, 2
	land := effectstest.DiscoverLibraryCard(me.ID, "Library Island", "Basic Land — Island", "")
	g.WithWriteLock(func() {
		me.Library.PushTop(bear)
		me.Library.PushTop(land)
	})
	f012Walk(t, g, f012Oteclan.Oracle)
	effectstest.PassPriorityAroundTable(t, g) // the planeswalk trigger: chaos ensues
	effectstest.PassPriorityAroundTable(t, g) // the chaos ability: discover 3
	effectstest.AnswerMayCastPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Library Bear" && c.Controller == me.ID {
			found = true
		}
	}
	if !found {
		t.Error("the discovered creature was not cast")
	}
}

func TestF012GrandPrixStartsEveryonesEnginesAndPaysTheLeaders(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f012Grand)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	// Walk away from it (nobody has speed, so nobody is the leader) and back in,
	// settling each trigger on its own so no ordering prompt is raised.
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	for _, s := range g.Seats {
		if n, _ := effectstest.CountTokensNamed(g, s.ID, "Treasure"); n != 0 {
			t.Fatalf("a Treasure was made with nobody having speed")
		}
	}
	g.WithWriteLock(func() {
		c, err := g.PlanarDeck.Remove(effectstest.PlaneID(g, f012Grand.Oracle))
		if err != nil {
			t.Fatalf("plane is not in the planar deck: %v", err)
		}
		g.PlanarDeck.PushTop(c)
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	for i, s := range g.Seats {
		if got := g.SpeedOf(s.ID); got != 1 {
			t.Errorf("seat %d speed %d, want 1", i, got)
		}
	}
	// A player who already has speed keeps it, and the leader gets the Treasures.
	g.SetSpeedForTest(g.Seats[1].ID, 3)
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	for i, s := range g.Seats {
		n, _ := effectstest.CountTokensNamed(g, s.ID, "Treasure")
		want := 0
		if i == 1 {
			want = 3
		}
		if n != want {
			t.Errorf("seat %d has %d Treasures, want %d", i, n, want)
		}
	}
}

func TestF012GrandPrixEndStepPutsSpeedCountersOnACreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f012Grand)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.SetSpeedForTest(me.ID, 3)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterOnBattlefieldCard(g, bear, game.CounterPlusOne); got != 3 {
		t.Errorf("%d +1/+1 counters, want 3 (the planar controller's speed)", got)
	}
}

func TestF012PursuedManifestsDreadOnlyWithATappedCreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f012Pursued)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	before := len(g.Battlefield.Cards)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.AnswerManifestDread(t, g, me.ID)
	if len(g.Battlefield.Cards) != before+1 {
		t.Errorf("battlefield grew by %d, want 1 face-down creature", len(g.Battlefield.Cards)-before)
	}
}

func TestF012PursuedDoesNothingWithoutATappedCreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f012Pursued)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	before := len(g.Battlefield.Cards)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.Battlefield.Cards) != before {
		t.Error("manifest dread happened with no tapped creature")
	}
}

func TestF012PursuedChaosExilesACreatureAndReturnsItUnderItsOwner(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f012Pursued)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 3, 3)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == theirs {
				g.Battlefield.Cards[i].Counters = map[string]int{game.CounterPlusOne: 2}
			}
		}
	})
	f012Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	returned := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Theirs" && c.Controller == opp.ID {
			returned = effectstest.CounterOnBattlefieldCard(g, c.InstanceID, game.CounterPlusOne) == 0
		}
	}
	if !returned {
		t.Error("the creature did not return as a new object under its owner's control")
	}
}

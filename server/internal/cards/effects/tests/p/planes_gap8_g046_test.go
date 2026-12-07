package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_gap8_g046_test.go — S82 GAP8 batch g046, seam S8-28 (#6479): the
// planes of the combat one-offs, on the plane harness.

var (
	PlaneValorsReach = effectstest.PlaneFixture{Oracle: "61b5984a-de6a-4d5a-8b20-e2fb3b553a34", Name: "Valor's Reach", TypeLine: "Plane — Kylem"}
	PlaneCityHall    = effectstest.PlaneFixture{Oracle: "36aac8aa-d6f0-4e53-a280-73b01e040f35", Name: "City Hall", TypeLine: "Plane — Chicago"}
)

func TestG046PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneValorsReach, PlaneCityHall)
}

func TestG046ValorsReachGivesExactlyTwoAttackersDoubleStrike(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneValorsReach)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	home := effectstest.B12Creature(g, me.ID, "Bear C", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if !effectstest.P1g2HasKeyword(g, id, "double strike") {
			t.Errorf("attacker %s has no double strike", id)
		}
	}
	if effectstest.P1g2HasKeyword(g, home, "double strike") {
		t.Error("the creature that stayed home gained double strike")
	}
}

func TestG046ValorsReachDoesNothingForThreeAttackers(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneValorsReach)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, me.ID, "Bear C", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, a, b, c)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b, c} {
		if effectstest.P1g2HasKeyword(g, id, "double strike") {
			t.Errorf("attacker %s gained double strike with three attacking", id)
		}
	}
}

func g046PhasesAdded(g *game.Game) int {
	n := 0
	g.ReadSnapshot(func() {
		for _, ev := range g.EventsThisTurn() {
			if ev.Kind == game.EventPhasesAdded {
				n++
			}
		}
	})
	return n
}

func TestG046ValorsReachChaosUntapsTwoAndAddsACombatAndMainInAMainPhase(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneValorsReach)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{a, b, theirs} {
			_ = g.TapTargetForEffect(id)
		}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTargets(ch.ID, ch.Chooser, []game.TargetRef{effectstest.CardRef(a), effectstest.CardRef(theirs)}); err == nil {
		t.Fatal("an opponent's creature is not one your team controls")
	}
	if err := g.ResolvePickTargets(ch.ID, ch.Chooser, []game.TargetRef{effectstest.CardRef(a), effectstest.CardRef(b)}); err != nil {
		t.Fatalf("two of your creatures: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if effectstest.TmtB1Card(t, g, id).Tapped {
			t.Errorf("%s is still tapped", id)
		}
	}
	if !effectstest.TmtB1Card(t, g, theirs).Tapped {
		t.Error("the untargeted creature untapped")
	}
	if n := g046PhasesAdded(g); n != 1 {
		t.Fatalf("%d phase additions, want one (a combat and a main phase) in a main phase", n)
	}
}

func TestG046ValorsReachChaosOutsideAMainPhaseAddsNoPhase(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneValorsReach)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	if g.Turn.Step != game.StepUpkeep {
		effectstest.AdvanceTo(t, g, game.StepEnd)
	}
	me := g.Seats[g.Turn.ActiveSeat]
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if ch := effectstest.LatestPickTarget(g, me.ID); ch != nil {
		if err := g.ResolvePickTargets(ch.ID, ch.Chooser, nil); err != nil {
			t.Fatalf("no targets: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := g046PhasesAdded(g); n != 0 {
		t.Fatalf("%d phase additions outside a main phase, want none", n)
	}
}

func TestG046CityHallMakesYouTheMonarchWhenYouPlaneswalkThere(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneCityHall)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	planeswalkToPlane(t, g, PlaneCityHall.Oracle)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Monarch != me.ID {
		t.Fatalf("monarch %v, want the planar controller %v", g.Monarch, me.ID)
	}
}

func TestG046CityHallChaosTreasuresRestrictEachPlayerWhoTakesThem(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneCityHall)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	order := effects.SeatsFromActive(g)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	yes := map[uuid.UUID]bool{order[0]: true, order[1]: true, order[2]: false, order[3]: true}
	for _, p := range order {
		effectstest.AnswerMayChoice(t, g, p, yes[p])
	}
	for _, p := range order {
		want := 0
		if yes[p] {
			want = 2
		}
		var n, tapped int
		g.ReadSnapshot(func() {
			for _, c := range g.Battlefield.Cards {
				if c.Controller == p && c.IsToken() && c.Name == "Treasure" {
					n++
					if c.Tapped {
						tapped++
					}
				}
			}
		})
		if n != want || tapped != want {
			t.Errorf("player %v has %d Treasures (%d tapped), want %d tapped", p, n, tapped, want)
		}
		var restricted bool
		g.ReadSnapshot(func() {
			for _, s := range g.PlayerByIDForEffect(p).Statics {
				if s.CantAttack.Protected == me.ID && s.CantAttack.Scope.PlayerOnly {
					restricted = true
				}
			}
		})
		if wantR := yes[p] && p != me.ID; restricted != wantR {
			t.Errorf("player %v restricted %v, want %v", p, restricted, wantR)
		}
	}
}

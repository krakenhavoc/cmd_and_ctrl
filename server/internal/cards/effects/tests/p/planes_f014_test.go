package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_f014_test.go — Unknown Event planes, gap batch f014 (#6479, S82).

var (
	f014Sphere    = effectstest.PlaneFixture{Oracle: "bc7a3c30-79af-4c60-83b7-8b1984a12e61", Name: "The Sphere", TypeLine: "Plane — Las Vegas"}
	f014WindyCity = effectstest.PlaneFixture{Oracle: "04491781-0e6a-4a30-a69f-db226702adfc", Name: "The Windy City", TypeLine: "Plane — Chicago"}
)

func TestF014PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, f014Sphere, f014WindyCity)
}

// f014Blocked reports that `attacker` became blocked by a creature of `defender`.
func f014Blocked(g *game.Game, attacker, defender uuid.UUID) {
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBecomesBlocked, Source: attacker, CardID: attacker, Target: attacker, Actor: defender})
	})
	g.RunStateChecksForTest()
}

func TestF014SphereRoundsABlockedCreatureUpToTheNearestFive(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f014Sphere)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, tc := range []struct {
		name         string
		p, t         int
		wantP, wantT int
	}{
		{"Six-Seven", 6, 7, 10, 10},
		{"Three-One", 3, 1, 5, 5},
		{"Five-Five", 5, 5, 5, 5},
		{"Zero-Ten", 0, 10, 0, 10},
	} {
		id := effectstest.B12Creature(g, me.ID, tc.name, "Creature — Test", tc.p, tc.t)
		f014Blocked(g, id, opp.ID)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.LayeredCard(t, g, id)
		if c.CurrentPower() != tc.wantP || c.CurrentToughness() != tc.wantT {
			t.Errorf("%s is %d/%d after being blocked, want %d/%d", tc.name, c.CurrentPower(), c.CurrentToughness(), tc.wantP, tc.wantT)
		}
	}
}

func TestF014SphereDoesNotRoundAnOpponentsCreatureAndSeesLaterChanges(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f014Sphere)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := effectstest.B12Creature(g, opp.ID, "Their Six", "Creature — Test", 6, 6)
	f014Blocked(g, theirs, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, theirs); c.CurrentPower() != 6 {
		t.Errorf("an opponent's blocked creature was rounded to %d", c.CurrentPower())
	}
	mine := effectstest.B12Creature(g, me.ID, "My Two", "Creature — Test", 2, 2)
	f014Blocked(g, mine, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if err := g.AddCounterByForEffect(me.ID, mine, game.CounterPlusOne, 1); err != nil {
			t.Errorf("AddCounterByForEffect: %v", err)
		}
	})
	if c := effectstest.LayeredCard(t, g, mine); c.CurrentPower() != 6 {
		t.Errorf("a counter put on the rounded 5/5 gives %d power, want 6 (the rounding lasts)", c.CurrentPower())
	}
}

func TestF014SphereChaosAmassesAFanArmyAndIsAnArmyAfterwards(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f014Sphere)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	var army *game.Card
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == me.ID && c.IsToken() {
			army = c
		}
	}
	if army == nil {
		t.Fatal("chaos made no Army token")
	}
	lc := effectstest.LayeredCard(t, g, army.InstanceID)
	if lc.CurrentPower() != 5 || lc.CurrentToughness() != 5 || !lc.HasColor("R") || !lc.HasSubtype("Fan") || !lc.HasSubtype("Army") {
		t.Errorf("the token is %d/%d %q colours %v, want a red 5/5 Fan Army", lc.CurrentPower(), lc.CurrentToughness(), lc.TypeLine, lc.Colors)
	}
	// With an Army already out, the counters go on it and it becomes a Fan.
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d tokens after the second chaos, want the one Army", n)
	}
	if lc := effectstest.LayeredCard(t, g, army.InstanceID); lc.CurrentPower() != 10 {
		t.Errorf("the Army is %d/%d after the second amass, want 10/10", lc.CurrentPower(), lc.CurrentToughness())
	}
}

func TestF014WindyCityPutsAFlyingCounterOnANontokenCreatureWithoutFlying(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f014WindyCity)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	token := effectstest.PushVanillaCreature(g, me.ID, "Their Token", 1, 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == token {
				g.Battlefield.Cards[i].TypeLine = "Token Creature — Bear"
			}
		}
	})
	bird := effectstest.B12Creature(g, me.ID, "Bird", "Creature — Bird", 1, 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bird {
				g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, "flying")
			}
		}
	})
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	// The harness starts on this plane: walk away (its away trigger has nothing
	// to remove) and settle that before coming back.
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	planeswalkToPlane(t, g, f014WindyCity.Oracle)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no pick_target prompt")
	}
	for name, id := range map[string]uuid.UUID{"a token": token, "a creature with flying": bird, "an opponent's creature": theirs} {
		if err := g.ResolvePickTargets(pick.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: id}}); err == nil {
			t.Errorf("%s was accepted as the target", name)
		}
	}
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, bear, game.CounterFlying); n != 1 {
		t.Fatalf("%d flying counters, want 1", n)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "flying") {
		t.Error("a creature with a flying counter does not have flying")
	}
}

func TestF014WindyCityChaosExilesAFlyerAndItsOwnerMayCastItForTwo(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f014WindyCity)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dragon := effectstest.B12Creature(g, opp.ID, "Dragon", "Creature — Dragon", 4, 4)
	ground := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == dragon {
				g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, "flying")
			}
		}
	})
	rollChaos(t, g, me.ID)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no pick_target prompt")
	}
	if err := g.ResolvePickTargets(pick.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: ground}}); err == nil {
		t.Error("a creature without flying was accepted as the target")
	}
	effectstest.AnswerPickTarget(t, g, dragon)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AssertAirbent(t, g, dragon, opp.ID)
	perm, _ := effectstest.AirbendGrantOn(g, dragon)
	if perm.Cost != "{2}" || perm.Player != opp.ID {
		t.Errorf("the grant is %q for %v, want {2} for its owner", perm.Cost, perm.Player)
	}
}

func TestF014WindyCityPlaneswalkingAwayRemovesEveryFlyingCounter(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f014WindyCity)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	for _, id := range []uuid.UUID{mine, theirs} {
		g.WithWriteLock(func() {
			if err := g.AddCounterByForEffect(me.ID, id, game.CounterFlying, 2); err != nil {
				t.Errorf("AddCounterByForEffect: %v", err)
			}
		})
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{mine, theirs} {
		if n := effectstest.CounterCount(g, id, game.CounterFlying); n != 0 {
			t.Errorf("%d flying counters left on a creature", n)
		}
	}
}

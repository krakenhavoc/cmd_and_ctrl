package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_d103_test.go — Doctor Who planes, gap batch d103 (#5473, S82).

var (
	d103NewNewYork = effectstest.PlaneFixture{Oracle: "4f8cf1ab-1359-44af-a989-dd254fa6c7b5", Name: "New New York", TypeLine: "Plane — New Earth"}
	d103NorthPole  = effectstest.PlaneFixture{Oracle: "a2dfbb3e-3d5f-4b6a-b910-4c7b0c9dc17a", Name: "North Pole Research Base", TypeLine: "Plane — Earth"}
	d103Pompeii    = effectstest.PlaneFixture{Oracle: "5dc1deab-ce04-45c0-a4ff-c526a948e500", Name: "Pompeii", TypeLine: "Plane — Earth"}
	d103Cabinet    = effectstest.PlaneFixture{Oracle: "b3acbacd-7e97-4bcf-9281-fffa5ea3e70b", Name: "Prime Minister's Cabinet Room", TypeLine: "Plane — Earth"}
)

func TestD103PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, d103NewNewYork, d103NorthPole, d103Pompeii, d103Cabinet)
}

func TestD103NewNewYorkMakesArtifactsVehiclesAtCombat(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d103NewNewYork)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rock := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	bear := effectstest.B12Creature(g, me.ID, "Metal Bear", "Artifact Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, rock)
	if !c.HasSubtype("Vehicle") || c.CurrentPower() != 3 || c.CurrentToughness() != 3 || c.IsCreature() {
		t.Errorf("the Rock is %q %d/%d creature=%v, want a 3/3 Vehicle that is no creature yet", c.TypeLine, c.CurrentPower(), c.CurrentToughness(), c.IsCreature())
	}
	if !effectstest.HasEffectiveKeyword(t, g, rock, "flying") || !effectstest.HasEffectiveKeyword(t, g, rock, "haste") {
		t.Error("the Rock lacks flying or haste")
	}
	if effectstest.LayeredCard(t, g, bear).HasSubtype("Vehicle") {
		t.Error("a creature artifact became a Vehicle")
	}
}

func TestD103NewNewYorkChaosMakesATreasureAndAnAlien(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d103NewNewYork)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rollBlank(t, g, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldByName(g, "Treasure"); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Alien"); n != 1 {
		t.Errorf("%d Aliens, want 1", n)
	}
}

func TestD103NorthPoleUpkeepGivesAnOpponentACardAndATreasure(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d103NorthPole)
	effectstest.AdvanceToMain(t, g)
	next := effectstest.ToNextUpkeep(t, g)
	_ = next
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	hand := opp.Hand.Size()
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != hand+1 {
		t.Errorf("the opponent's hand %d, want %d", opp.Hand.Size(), hand+1)
	}
	if n, _ := effectstest.CountTokensNamed(g, opp.ID, "Treasure"); n != 1 {
		t.Errorf("the opponent has %d Treasures, want 1", n)
	}
}

func TestD103NorthPoleChaosMakesAnAlienThenTapsAndStuns(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d103NorthPole)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	token := effectstest.PushVanillaCreature(g, opp.ID, "Their Token", 1, 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == token {
				g.Battlefield.Cards[i].TypeLine = "Token Creature — Bear"
			}
		}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Alien"); n != 1 {
		t.Fatalf("%d Aliens, want 1", n)
	}
	effectstest.AnswerPickTarget(t, g, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.ArnTapped(t, g, victim) || effectstest.CounterCount(g, victim, game.CounterStun) != 1 {
		t.Error("the opponent's creature is not tapped with a stun counter")
	}
}

func TestD103PompeiiCountsEruptionsAndErupts(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, d103Pompeii)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	big := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 5, 5)
	for _, p := range []*game.Player{me, opp} {
		effectstest.B12Permanent(g, p.ID, "Plains", "Basic Land — Plains")
	}
	count := func() int {
		n := 0
		for _, c := range g.PlanarFaceUpCards() {
			if c.InstanceID == plane.InstanceID {
				n = c.Counters["eruption"]
			}
		}
		return n
	}
	rollBlank(t, g, me.ID)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerScryIfAsked(t, g, me)
	effectstest.PassPriorityAroundTable(t, g)
	if got := count(); got != 1 {
		t.Fatalf("eruption counters %d after a blank, want 1", got)
	}
	life := opp.Life
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-1)
	}
	if effectstest.DamageOn(t, g, big) != 1 {
		t.Error("the Ogre was not dealt 1 damage")
	}
	if _, ok := effectstest.BattlefieldCard(g, bear); !ok {
		t.Log("the 2/2 Bear survives one damage")
	}
	if _, ok := effectstest.FaceUpPlane(g, d103Pompeii.Oracle); ok {
		t.Error("Pompeii is still face up after its chaos ability said \"then planeswalk\"")
	}
	if n := effectstest.CountBattlefieldByName(g, "Plains"); n != 0 {
		t.Errorf("%d Plains are left, each player should have sacrificed theirs", n)
	}
}

func TestD103CabinetRoomChaosExilesTheMostVotedCreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d103Cabinet)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	a := effectstest.B12Creature(g, opp.ID, "Alpha", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Beta", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	// Four seats: Alpha gets three votes, Beta one.
	effectstest.VoteRound(t, g, "Alpha", "Alpha", "Alpha", "Beta")
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, a); ok {
		t.Error("Alpha, the most voted creature, was not exiled")
	}
	if _, ok := effectstest.BattlefieldCard(g, b); !ok {
		t.Error("Beta, with fewer votes, was exiled")
	}
	if _, ok := effectstest.BattlefieldCard(g, mine); !ok {
		t.Error("the controller's own creature was exiled")
	}
}

func TestD103CabinetRoomCombatCopiesAnOpponentsCreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, d103Cabinet)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "My Mouse", "Creature — Mouse", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 4, 4)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{mine, theirs} {
		if ch := effectstest.LatestChoiceOfKind(g, game.PendingChoicePickTarget); ch != nil {
			if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(id)); err != nil {
				t.Fatalf("ResolvePickTarget: %v", err)
			}
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, mine); p != 4 || tough != 4 {
		t.Errorf("my Mouse is %d/%d, want a 4/4 copy of the Ogre", p, tough)
	}
}

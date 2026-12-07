package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Planes of seam S8-08 (#6479): triggers whose targets are chosen by a
// player other than the planar controller.

var (
	PlaneJacesCapenna = effectstest.PlaneFixture{Oracle: "ac410778-30be-4f32-9731-0df2e066871a", Name: "Jace's Capenna", TypeLine: "Plane — New Capenna"}
	PlaneGrandOssuary = effectstest.PlaneFixture{Oracle: "fb9651f5-1aec-4812-a044-3c1b60e6651f", Name: "Grand Ossuary", TypeLine: "Plane — Ravnica"}
	PlaneImmersturm   = effectstest.PlaneFixture{Oracle: "ece3b5ed-3c07-4586-bf99-72bc1aa6ccef", Name: "Immersturm", TypeLine: "Plane — Valla"}
)

func TestJacesCapennaMakesAnAngelOnPlaneswalkAndUpkeep(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneJacesCapenna)
	g, _ := effectstest.NewPlaneGame(t, PlaneJacesCapenna)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	planeswalkToPlane(t, g, PlaneJacesCapenna.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, me.ID, "Angel")); n != 1 {
		t.Fatalf("%d Angels after planeswalking here, want 1", n)
	}
	next := effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, next.ID, "Angel")); n != 1 {
		t.Errorf("%d Angels for the new planar controller at their upkeep, want 1", n)
	}
}

func TestJacesCapennaTheDeadAngelsControllerChoosesWhatToDestroy(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneJacesCapenna)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	angel := effectstest.B12Creature(g, opp.ID, "Their Angel", "Creature — Angel", 2, 2)
	rock := effectstest.B12Permanent(g, me.ID, "My Rock", "Artifact")
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: opp.ID}, angel); err != nil {
		t.Fatalf("kill the Angel: %v", err)
	}
	g.RunStateChecksForTest()
	ch := effectstest.PickTargetPrompt(t, g)
	if ch.Chooser != opp.ID {
		t.Fatalf("the prompt is for %s, want the dead Angel's controller %s", ch.Chooser, opp.ID)
	}
	if err := g.ResolvePickTarget(ch.ID, opp.ID, game.TargetRef{Kind: game.TargetCard, ID: bear}); err == nil {
		t.Fatal("a creature was accepted as a noncreature permanent")
	}
	if err := g.ResolvePickTarget(ch.ID, opp.ID, game.TargetRef{Kind: game.TargetCard, ID: rock}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the chosen noncreature permanent survived")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("the creature was destroyed")
	}
}

func TestJacesCapennaIgnoresANonAngelDeath(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneJacesCapenna)
	effectstest.AdvanceToMain(t, g)
	opp := effectstest.OpponentOf(g)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: opp.ID}, bear); err != nil {
		t.Fatalf("kill: %v", err)
	}
	g.RunStateChecksForTest()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget {
			t.Fatal("a non-Angel death triggered the plane")
		}
	}
}

func TestJacesCapennaChaosMakesAnAngelPerPlanarRollThisTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneJacesCapenna)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	// No roll this turn: chaos from an effect makes none.
	g.WithWriteLock(func() { g.ChaosEnsuesForEffect(me.ID, uuid.Nil) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, me.ID, "Angel")); n != 0 {
		t.Fatalf("%d Angels with no roll this turn, want 0", n)
	}
	g.WithWriteLock(func() {
		g.Planechase.RolledTurnSeq = g.Turn.Seq
		g.Planechase.Rolled = []game.PlanarRollCount{{Player: me.ID, N: 2}, {Player: opp.ID, N: 1}}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s702Tokens(g, me.ID, "Angel")); n != 3 {
		t.Errorf("%d Angels after three rolls this turn by two players, want 3", n)
	}
}

func TestImmersturmTheEnteringCreaturesControllerChoosesAndDeals(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneImmersturm)
	for _, yes := range []bool{true, false} {
		g, _ := effectstest.NewPlaneGame(t, PlaneImmersturm)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		victim := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
		effectstest.EnterFromHand(t, g, opp.ID, "Hill Giant", "Creature — Giant", "")
		ch := effectstest.PickTargetPrompt(t, g)
		if ch.Chooser != opp.ID {
			t.Fatalf("the prompt is for %s, want the entering creature's controller %s (not the planar controller %s)", ch.Chooser, opp.ID, me.ID)
		}
		life := victim.Life
		if err := g.ResolvePickTarget(ch.ID, opp.ID, game.TargetRef{Kind: game.TargetPlayer, ID: victim.ID}); err != nil {
			t.Fatalf("pick: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerConfirmFor(t, g, opp, yes)
		want := life
		if yes {
			want = life - 2 // EnterFromHand's 2/1
		}
		if victim.Life != want {
			t.Errorf("yes=%v: victim life %d → %d, want %d", yes, life, victim.Life, want)
		}
	}
}

func TestImmersturmChaosBlinksTheTargetBackToItsOwner(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneImmersturm)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	theirs := effectstest.B12Creature(g, opp.ID, "Stolen Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == theirs {
				g.Battlefield.Cards[i].Controller = me.ID
			}
		}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Fatal("the creature was not exiled (it is the same object)")
	}
	back := s808OnBattlefield(t, g, "Stolen Bear")
	if c := effectstest.TmtB1Card(t, g, back); c.Controller != opp.ID {
		t.Errorf("the creature came back under %s, want its owner %s", c.Controller, opp.ID)
	}
	// It entered, so the first ability asks its controller.
	if ch := effectstest.PickTargetPrompt(t, g); ch.Chooser != opp.ID {
		t.Errorf("the returning creature's entry asked %s, want its owner %s", ch.Chooser, opp.ID)
	}
}

// s808OnBattlefield is the battlefield permanent named name.
func s808OnBattlefield(t *testing.T, g *game.Game, name string) uuid.UUID {
	t.Helper()
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			return c.InstanceID
		}
	}
	t.Fatalf("no %s on the battlefield", name)
	return uuid.Nil
}

func TestGrandOssuaryTheDeadCreaturesControllerDistributesItsPower(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneGrandOssuary)
	g, _ := effectstest.NewPlaneGame(t, PlaneGrandOssuary)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	dead := effectstest.B12Creature(g, opp.ID, "Their Giant", "Creature — Giant", 3, 3)
	a := effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	b := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: opp.ID}, dead); err != nil {
		t.Fatalf("kill: %v", err)
	}
	g.RunStateChecksForTest()
	ch := effectstest.PickTargetPrompt(t, g)
	if ch.Chooser != opp.ID {
		t.Fatalf("the prompt is for %s, want the dead creature's controller %s", ch.Chooser, opp.ID)
	}
	card := func(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetCard, ID: id} }
	if err := g.ResolvePickTargetsDivided(ch.ID, opp.ID, []game.TargetRef{card(mine)}, nil); err == nil {
		t.Fatal("a creature the chooser does not control was accepted")
	}
	if err := g.ResolvePickTargetsDivided(ch.ID, opp.ID, []game.TargetRef{card(a), card(b)}, map[uuid.UUID]int{a: 2, b: 2}); err == nil {
		t.Fatal("a division of 4 was accepted for a 3-power creature")
	}
	if err := g.ResolvePickTargetsDivided(ch.ID, opp.ID, []game.TargetRef{card(a), card(b)}, map[uuid.UUID]int{a: 2, b: 1}); err != nil {
		t.Fatalf("divide: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.TmtB1Card(t, g, a).Counters[game.CounterPlusOne]; got != 2 {
		t.Errorf("the Elf has %d +1/+1 counters, want 2", got)
	}
	if got := effectstest.TmtB1Card(t, g, b).Counters[game.CounterPlusOne]; got != 1 {
		t.Errorf("the Bear has %d +1/+1 counters, want 1", got)
	}
}

func TestGrandOssuaryChaosTradesEachPlayersCreaturesForSaprolingsThenPlaneswalks(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneGrandOssuary)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	m1 := effectstest.B12Creature(g, me.ID, "My Giant", "Creature — Giant", 3, 3)
	m2 := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	o1 := effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{m1, m2, o1} {
		if g.Battlefield.Contains(id) {
			t.Error("a creature was not exiled")
		}
	}
	if n := len(s702Tokens(g, me.ID, "Saproling")); n != 5 {
		t.Errorf("%d Saprolings for the planar controller, want 5", n)
	}
	if n := len(s702Tokens(g, opp.ID, "Saproling")); n != 1 {
		t.Errorf("%d Saprolings for the opponent, want 1", n)
	}
	if _, ok := effectstest.FaceUpPlane(g, PlaneGrandOssuary.Oracle); ok {
		t.Error("the planar controller did not planeswalk away")
	}
}

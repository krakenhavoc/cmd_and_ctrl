package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// occupations_s9_18_test.go — the Control Point battles (GAP9 seam S9-18,
// batch h030, #6479): Occupation of Kulrath and Occupation of Llanowar.

const (
	s918Kulrath  = "99763d8f-a251-47b9-83e6-153a023628c0"
	s918Llanowar = "e504070d-f38d-4240-b602-6d4e38c9155a"
)

func TestS918OccupationsAreRegisteredFull(t *testing.T) {
	for id, name := range map[string]string{s918Kulrath: "Occupation of Kulrath", s918Llanowar: "Occupation of Llanowar"} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %+v", name, ok, spec.Completeness)
		}
	}
}

// s918Enter puts a Control Point battle onto the battlefield from
// `owner`'s hand.
func s918Enter(t *testing.T, g *game.Game, owner *game.Player, oracle, name string, defense int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	owner.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, OracleID: oracle, TypeLine: "Battle — Control Point",
		Owner: owner.ID, Controller: owner.ID, StartingDefense: defense,
	})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: owner.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatalf("move battle to battlefield: %v", err)
	}
	return id
}

func s918Battle(g *game.Game, id uuid.UUID) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}

// s918BattleByOracle is the battle with `oracle` on the battlefield: a
// battle that left and came back is a new object (CR 400.7).
func s918BattleByOracle(g *game.Game, oracle string) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].OracleID == oracle {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}

// s918NoProtectorPrompt fails if a protector question is open.
func s918NoProtectorPrompt(t *testing.T, g *game.Game) {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseProtector {
			t.Fatal("a Control Point asked for a protector")
		}
	}
}

func s918CanAttack(g *game.Game, player, target uuid.UUID) bool {
	ok := false
	g.WithWriteLock(func() {
		for _, r := range g.AttackTargetsForEffect(player) {
			if r.ID == target {
				ok = true
			}
		}
	})
	return ok
}

// s918DeclineLoot answers Kulrath's "you may discard a card" with no.
func s918DeclineLoot(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil {
			if err := g.ResolveChooseCards(c.ID, c.Chooser, nil); err != nil {
				t.Fatalf("decline the discard: %v", err)
			}
			return
		}
	}
}

func TestS918KulrathChoosesNoProtectorAndAnyOpponentMayAttackIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := s918Enter(t, g, me, s918Kulrath, "Occupation of Kulrath", 2)
	s918NoProtectorPrompt(t, g)
	b := s918Battle(g, id)
	if b == nil || b.Counters[game.CounterDefense] != 2 {
		t.Fatalf("the battle did not enter with its 2 defense counters: %+v", b)
	}
	if b.ProtectorPlayerID != uuid.Nil {
		t.Errorf("protector %v, want none", b.ProtectorPlayerID)
	}
	for _, p := range g.Seats {
		want := p.ID != me.ID
		if got := s918CanAttack(g, p.ID, id); got != want {
			t.Errorf("seat %s may attack the Control Point: %v, want %v", p.Name, got, want)
		}
	}
	_ = active
}

func TestS918KulrathDefeatedByAnOpponentsCombatDamageComesBackUnderTheirControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := s918Enter(t, g, me, s918Kulrath, "Occupation of Kulrath", 2)
	s918DeclineLoot(t, g)
	attacker := effectstest.PushCreatureToBattlefieldForTest(g, active.ID, "Raider")
	effectstest.AdvanceToStepInTurn(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, id); err != nil {
		t.Fatalf("attack the Control Point: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceToStepInTurn(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	b := s918BattleByOracle(g, s918Kulrath)
	if b == nil {
		t.Fatal("the defeated Control Point is not back on the battlefield")
	}
	if b.InstanceID == id {
		t.Error("the returned battle is the same object")
	}
	if b.Controller != active.ID {
		t.Errorf("it came back under %v's control, want the attacker's controller", b.Controller)
	}
	if b.Counters[game.CounterDefense] != 2 {
		t.Errorf("it came back with %d defense counters, want its printed 2", b.Counters[game.CounterDefense])
	}
	if b.ProtectorPlayerID != uuid.Nil {
		t.Error("it chose a protector on its return")
	}
	// Its entry trigger is its new controller's.
	asked := false
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseCards && c.Chooser == active.ID {
			asked = true
		}
	}
	if !asked {
		t.Error("the returned battle's entry trigger did not ask its new controller")
	}
	// Now its former controller may attack it, and the new one may not.
	if s918CanAttack(g, active.ID, b.InstanceID) || !s918CanAttack(g, me.ID, b.InstanceID) {
		t.Error("the attack rights did not follow the new controller")
	}
}

func TestS918KulrathDefeatedByItsControllerStaysInTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := s918Enter(t, g, me, s918Kulrath, "Occupation of Kulrath", 2)
	s918DeclineLoot(t, g)
	mine := effectstest.PushCreatureToBattlefieldForTest(g, me.ID, "My Pinger")
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(mine, id, 2); err != nil {
			t.Fatalf("damage the battle: %v", err)
		}
	})
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if s918Battle(g, id) != nil {
		t.Fatal("a Control Point its own controller defeated came back")
	}
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
		t.Errorf("the battle is in %v, want its owner's graveyard", z)
	}
}

func TestS918LlanowarComesBackWithFourDefenseAndPumpsOnYourCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := s918Enter(t, g, opp, s918Llanowar, "Occupation of Llanowar", 4)
	s918NoProtectorPrompt(t, g)
	theirs := effectstest.PushCreatureToBattlefieldForTest(g, me.ID, "Burner")
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(theirs, id, 3); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if b := s918Battle(g, id); b == nil || b.Counters[game.CounterDefense] != 1 {
		t.Fatal("three damage did not leave the battle at 1 defense")
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(theirs, id, 5); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	b := s918BattleByOracle(g, s918Llanowar)
	if b == nil || b.Controller != me.ID {
		t.Fatalf("the defeated Llanowar is %+v, want it back under the defeater's control", b)
	}
	if b.Counters[game.CounterDefense] != 4 {
		t.Errorf("%d defense counters, want 4", b.Counters[game.CounterDefense])
	}
	// At the beginning of its new controller's combat: a +1/+1 counter.
	bear := effectstest.PushCreatureToBattlefieldForTest(g, me.ID, "Bear")
	effectstest.AdvanceToStepInTurn(t, g, game.StepBeginCombat)
	effectstest.AnswerFirstPickTarget(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID {
			n += c.Counters[game.CounterPlusOne]
		}
	}
	if n != 1 {
		t.Errorf("%d +1/+1 counters on the controller's creatures, want 1", n)
	}
	_ = bear
}

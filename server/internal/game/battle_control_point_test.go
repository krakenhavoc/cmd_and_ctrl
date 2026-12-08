package game

import (
	"testing"

	"github.com/google/uuid"
)

// battle_control_point_test.go — the Control Point battle type and the
// defeater on EventBattleDefeated (GAP9 seam S9-18, #6479).

func enterControlPointForTest(t *testing.T, g *Game, owner *Player, defense int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	owner.Hand.PushTop(Card{
		InstanceID: id, Name: "Point", TypeLine: "Battle — Control Point",
		Owner: owner.ID, Controller: owner.ID, StartingDefense: defense,
	})
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneHand, Owner: owner.ID}, ZoneRef{Kind: ZoneBattlefield}, id); err != nil {
		t.Fatalf("move battle to battlefield: %v", err)
	}
	return id
}

func battleDefeatedEvent(g *Game, id uuid.UUID) (Event, bool) {
	for _, ev := range g.Events {
		if ev.Kind == EventBattleDefeated && ev.CardID == id {
			return ev, true
		}
	}
	return Event{}, false
}

// TestControlPointChoosesNoProtector — CR 310.9a's battle with no
// defined type: only its controller protects it, so no question is
// asked, and every opponent may attack it (CR 310.9b).
func TestControlPointChoosesNoProtector(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me := g.Seats[0]
	id := enterControlPointForTest(t, g, me, 3)
	if protectorChoiceFor(g, me.ID) != nil {
		t.Fatal("a Control Point asked for a protector")
	}
	if protectorOf(g, id) != uuid.Nil {
		t.Error("a Control Point has a protector")
	}
	g.WithWriteLock(func() {
		if d := g.defendingPlayerForAttackLocked(id); d != me.ID {
			t.Errorf("defending player %v, want its controller", d)
		}
		for _, p := range g.Seats[1:] {
			if err := g.canAttackTargetLocked(p.ID, id); err != nil {
				t.Errorf("an opponent may not attack it: %v", err)
			}
		}
		if g.canAttackTargetLocked(me.ID, id) == nil {
			t.Error("its controller may attack it")
		}
	})
}

// TestBattleDefeatedNamesTheDefeater — the player whose source's damage
// took the last defense counter is the event's CauseController; a Siege
// still asks for a protector.
func TestBattleDefeatedNamesTheDefeater(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, opp := g.Seats[0], g.Seats[2]
	id := enterControlPointForTest(t, g, me, 3)
	src := uuid.New()
	g.Battlefield.PushTop(Card{InstanceID: src, Name: "Pinger", TypeLine: "Creature — Goblin", Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(src, id, 1); err != nil {
			t.Fatal(err)
		}
		if err := g.DealDamageToCreatureForEffect(src, id, 2); err != nil {
			t.Fatal(err)
		}
		g.runStateChecksLocked()
	})
	ev, ok := battleDefeatedEvent(g, id)
	if !ok {
		t.Fatal("the battle at zero defense was not defeated")
	}
	if BattleDefeaterOf(ev) != opp.ID {
		t.Errorf("defeater %v, want the damage source's controller %v", BattleDefeaterOf(ev), opp.ID)
	}

	siege := enterBattleForTest(t, g, me.ID, "Siege", 2)
	if protectorChoiceFor(g, me.ID) == nil {
		t.Error("a Siege no longer asks for a protector")
	}
	_ = siege
}
